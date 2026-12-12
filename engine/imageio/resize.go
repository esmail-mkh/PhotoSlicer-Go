package imageio

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"github.com/disintegration/imaging"
)

const (
	resampleShift = 14
	resampleOne   = 1 << resampleShift
	resampleHalf  = 1 << (resampleShift - 1)
)

type fixedKernel struct {
	start int
	taps  []int32
}

type kernelCacheKey struct {
	dstSize int
	srcSize int
}

// kernelCache shares precomputed Catmull-Rom weight tables across workers in a
// stitch run because comic chapters typically have many pages of the same size.
type kernelCache struct {
	mu    sync.RWMutex
	items map[kernelCacheKey][]fixedKernel
}

func newKernelCache() *kernelCache {
	return &kernelCache{
		items: make(map[kernelCacheKey][]fixedKernel, 8),
	}
}

func (kc *kernelCache) get(dstSize, srcSize int) []fixedKernel {
	if kc == nil {
		return buildCatmullRomKernels(dstSize, srcSize)
	}
	key := kernelCacheKey{dstSize: dstSize, srcSize: srcSize}
	kc.mu.RLock()
	k, ok := kc.items[key]
	kc.mu.RUnlock()
	if ok {
		return k
	}
	built := buildCatmullRomKernels(dstSize, srcSize)
	kc.mu.Lock()
	if existing, ok := kc.items[key]; ok {
		kc.mu.Unlock()
		return existing
	}
	kc.items[key] = built
	kc.mu.Unlock()
	return built
}

func catmullRomWeight(x float64) float64 {
	if x < 0 {
		x = -x
	}
	if x < 1.0 {
		return 1.5*x*x*x - 2.5*x*x + 1.0
	}
	if x < 2.0 {
		return -0.5*x*x*x + 2.5*x*x - 4.0*x + 2.0
	}
	return 0
}

func buildCatmullRomKernels(dstSize, srcSize int) []fixedKernel {
	du := float64(srcSize) / float64(dstSize)
	scale := du
	if scale < 1.0 {
		scale = 1.0
	}
	ru := math.Ceil(scale * 2.0)

	kernels := make([]fixedKernel, dstSize)
	maxTaps := int(ru*2) + 4
	backing := make([]int32, 0, dstSize*maxTaps)
	weightsF := make([]float64, 0, maxTaps)

	for v := 0; v < dstSize; v++ {
		fu := (float64(v)+0.5)*du - 0.5
		begin := int(math.Ceil(fu - ru))
		if begin < 0 {
			begin = 0
		}
		end := int(math.Floor(fu + ru))
		if end > srcSize-1 {
			end = srcSize - 1
		}

		weightsF = weightsF[:0]
		var sum float64
		for u := begin; u <= end; u++ {
			w := catmullRomWeight((float64(u) - fu) / scale)
			weightsF = append(weightsF, w)
			sum += w
		}

		// Trim leading/trailing zero weights so inner loops skip no-op taps.
		firstNZ := 0
		for firstNZ < len(weightsF) && weightsF[firstNZ] == 0 {
			firstNZ++
		}
		lastNZ := len(weightsF) - 1
		for lastNZ >= firstNZ && weightsF[lastNZ] == 0 {
			lastNZ--
		}

		if sum == 0 || firstNZ > lastNZ {
			nearest := int(math.Round(fu))
			if nearest < 0 {
				nearest = 0
			} else if nearest >= srcSize {
				nearest = srcSize - 1
			}
			startPos := len(backing)
			backing = append(backing, resampleOne)
			kernels[v] = fixedKernel{start: nearest, taps: backing[startPos : startPos+1]}
			continue
		}

		begin += firstNZ
		trimmed := weightsF[firstNZ : lastNZ+1]
		startPos := len(backing)
		var intSum int32
		maxIdx := 0
		maxAbs := -1.0
		for i, w := range trimmed {
			if a := math.Abs(w); a > maxAbs {
				maxAbs = a
				maxIdx = i
			}
			wi := int32(math.Round((w / sum) * resampleOne))
			backing = append(backing, wi)
			intSum += wi
		}
		// Keep exact unit gain so flat regions and gutters stay bit-exact.
		if intSum != resampleOne {
			backing[startPos+maxIdx] += resampleOne - intSum
		}
		kernels[v] = fixedKernel{
			start: begin,
			taps:  backing[startPos:len(backing)],
		}
	}
	return kernels
}

func clampU8(v int32) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

// resizeScratch holds reusable per-worker working buffers so stitching many
// pages avoids allocating megabytes of temporary memory per image.
type resizeScratch struct {
	rowRGB []uint8
	tmpRGB []uint8
	accR   []int32
	accG   []int32
	accB   []int32
}

var resizeScratchPool = sync.Pool{
	New: func() any {
		return &resizeScratch{}
	},
}

func (s *resizeScratch) ensureRowRGB(w int) []uint8 {
	need := w * 3
	if cap(s.rowRGB) < need {
		s.rowRGB = make([]uint8, need)
	}
	return s.rowRGB[:need]
}

func (s *resizeScratch) ensureTmpRGB(w, h int) []uint8 {
	need := w * h * 3
	if cap(s.tmpRGB) < need {
		s.tmpRGB = make([]uint8, need)
	}
	return s.tmpRGB[:need]
}

func (s *resizeScratch) ensureAcc(w int) ([]int32, []int32, []int32) {
	if cap(s.accR) < w {
		s.accR = make([]int32, w)
		s.accG = make([]int32, w)
		s.accB = make([]int32, w)
	}
	return s.accR[:w], s.accG[:w], s.accB[:w]
}

// loadOpaqueRowRGB reads row y (relative to bounds.Min.Y) of an opaque source
// image into dst (len == srcW*3).
func loadOpaqueRowRGB(src image.Image, srcB image.Rectangle, y int, dst []uint8) {
	srcW := srcB.Dx()
	if srcW <= 0 {
		return
	}
	_ = dst[srcW*3-1]
	absY := srcB.Min.Y + y

	switch im := src.(type) {
	case *image.RGBA:
		off := im.PixOffset(srcB.Min.X, absY)
		row := im.Pix[off : off+srcW*4]
		_ = row[srcW*4-1]
		for x, di, si := 0, 0, 0; x < srcW; x, di, si = x+1, di+3, si+4 {
			dst[di] = row[si]
			dst[di+1] = row[si+1]
			dst[di+2] = row[si+2]
		}
	case *image.NRGBA:
		off := im.PixOffset(srcB.Min.X, absY)
		row := im.Pix[off : off+srcW*4]
		_ = row[srcW*4-1]
		for x, di, si := 0, 0, 0; x < srcW; x, di, si = x+1, di+3, si+4 {
			dst[di] = row[si]
			dst[di+1] = row[si+1]
			dst[di+2] = row[si+2]
		}
	case *image.YCbCr:
		yOff := im.YOffset(srcB.Min.X, absY)
		yRow := im.Y[yOff : yOff+srcW]
		_ = yRow[srcW-1]
		switch im.SubsampleRatio {
		case image.YCbCrSubsampleRatio420, image.YCbCrSubsampleRatio422:
			if srcB.Min.X < 0 {
				for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
					ci := im.COffset(srcB.Min.X+x, absY)
					yy1 := int32(yRow[x]) * 0x10101
					cb1 := int32(im.Cb[ci]) - 128
					cr1 := int32(im.Cr[ci]) - 128
					dst[di] = clampU8((yy1 + 91881*cr1) >> 16)
					dst[di+1] = clampU8((yy1 - 22554*cb1 - 46802*cr1) >> 16)
					dst[di+2] = clampU8((yy1 + 116130*cb1) >> 16)
				}
				return
			}
			cOff := im.COffset(srcB.Min.X, absY)
			minXOdd := srcB.Min.X & 1
			cbBase := im.Cb[cOff:]
			crBase := im.Cr[cOff:]
			for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
				ci := (x + minXOdd) >> 1
				yy1 := int32(yRow[x]) * 0x10101
				cb1 := int32(cbBase[ci]) - 128
				cr1 := int32(crBase[ci]) - 128
				dst[di] = clampU8((yy1 + 91881*cr1) >> 16)
				dst[di+1] = clampU8((yy1 - 22554*cb1 - 46802*cr1) >> 16)
				dst[di+2] = clampU8((yy1 + 116130*cb1) >> 16)
			}
		case image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio440:
			cOff := im.COffset(srcB.Min.X, absY)
			cbRow := im.Cb[cOff : cOff+srcW]
			crRow := im.Cr[cOff : cOff+srcW]
			_ = cbRow[srcW-1]
			_ = crRow[srcW-1]
			for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
				yy1 := int32(yRow[x]) * 0x10101
				cb1 := int32(cbRow[x]) - 128
				cr1 := int32(crRow[x]) - 128
				dst[di] = clampU8((yy1 + 91881*cr1) >> 16)
				dst[di+1] = clampU8((yy1 - 22554*cb1 - 46802*cr1) >> 16)
				dst[di+2] = clampU8((yy1 + 116130*cb1) >> 16)
			}
		default:
			for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
				ci := im.COffset(srcB.Min.X+x, absY)
				yy1 := int32(yRow[x]) * 0x10101
				cb1 := int32(im.Cb[ci]) - 128
				cr1 := int32(im.Cr[ci]) - 128
				dst[di] = clampU8((yy1 + 91881*cr1) >> 16)
				dst[di+1] = clampU8((yy1 - 22554*cb1 - 46802*cr1) >> 16)
				dst[di+2] = clampU8((yy1 + 116130*cb1) >> 16)
			}
		}
	case *image.Gray:
		off := im.PixOffset(srcB.Min.X, absY)
		row := im.Pix[off : off+srcW]
		_ = row[srcW-1]
		for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
			v := row[x]
			dst[di] = v
			dst[di+1] = v
			dst[di+2] = v
		}
	default:
		for x, di := 0, 0; x < srcW; x, di = x+1, di+3 {
			r32, g32, b32, _ := src.At(srcB.Min.X+x, absY).RGBA()
			dst[di] = uint8(r32 >> 8)
			dst[di+1] = uint8(g32 >> 8)
			dst[di+2] = uint8(b32 >> 8)
		}
	}
}

// blitFlattenInto writes src (whose dimensions must match dstW x dstH) directly
// into dst starting at (0, dstY), flattening any transparency onto white.
func blitFlattenInto(dst *image.RGBA, dstY int, src image.Image, dstW, dstH int) {
	srcB := src.Bounds()
	switch im := src.(type) {
	case *image.RGBA:
		if IsOpaqueRGBA(im) {
			rowBytes := dstW * 4
			if im.Stride == rowBytes && dst.Stride == rowBytes && srcB.Min.X == im.Rect.Min.X {
				srcOff := im.PixOffset(srcB.Min.X, srcB.Min.Y)
				dstOff := dst.PixOffset(0, dstY)
				copy(dst.Pix[dstOff:dstOff+dstH*rowBytes], im.Pix[srcOff:srcOff+dstH*rowBytes])
				return
			}
			for y := 0; y < dstH; y++ {
				srcOff := im.PixOffset(srcB.Min.X, srcB.Min.Y+y)
				dstOff := dst.PixOffset(0, dstY+y)
				copy(dst.Pix[dstOff:dstOff+rowBytes], im.Pix[srcOff:srcOff+rowBytes])
			}
			return
		}
		// Premultiplied RGBA over solid white (255,255,255):
		// out = src + (255 - a)
		for y := 0; y < dstH; y++ {
			sOff := im.PixOffset(srcB.Min.X, srcB.Min.Y+y)
			dOff := dst.PixOffset(0, dstY+y)
			sRow := im.Pix[sOff : sOff+dstW*4]
			dRow := dst.Pix[dOff : dOff+dstW*4]
			_ = sRow[dstW*4-1]
			_ = dRow[dstW*4-1]
			for i := 0; i < dstW*4; i += 4 {
				a := sRow[i+3]
				if a == 255 {
					dRow[i] = sRow[i]
					dRow[i+1] = sRow[i+1]
					dRow[i+2] = sRow[i+2]
					dRow[i+3] = 255
				} else if a == 0 {
					dRow[i] = 255
					dRow[i+1] = 255
					dRow[i+2] = 255
					dRow[i+3] = 255
				} else {
					inv := uint32(255 - a)
					dRow[i] = uint8(min(uint32(sRow[i])+inv, 255))
					dRow[i+1] = uint8(min(uint32(sRow[i+1])+inv, 255))
					dRow[i+2] = uint8(min(uint32(sRow[i+2])+inv, 255))
					dRow[i+3] = 255
				}
			}
		}
		return
	case *image.NRGBA:
		if isKnownOpaqueImage(im) {
			rowBytes := dstW * 4
			if im.Stride == rowBytes && dst.Stride == rowBytes && srcB.Min.X == im.Rect.Min.X {
				srcOff := im.PixOffset(srcB.Min.X, srcB.Min.Y)
				dstOff := dst.PixOffset(0, dstY)
				copy(dst.Pix[dstOff:dstOff+dstH*rowBytes], im.Pix[srcOff:srcOff+dstH*rowBytes])
				return
			}
			for y := 0; y < dstH; y++ {
				srcOff := im.PixOffset(srcB.Min.X, srcB.Min.Y+y)
				dstOff := dst.PixOffset(0, dstY+y)
				copy(dst.Pix[dstOff:dstOff+rowBytes], im.Pix[srcOff:srcOff+rowBytes])
			}
			return
		}
	case *image.YCbCr, *image.Gray, *image.Gray16, *image.CMYK:
		dstRect := image.Rect(0, dstY, dstW, dstY+dstH)
		draw.Draw(dst, dstRect, src, srcB.Min, draw.Src)
		return
	}

	dstRect := image.Rect(0, dstY, dstW, dstY+dstH)
	draw.Draw(dst, dstRect, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dstRect, src, srcB.Min, draw.Over)
}

// resizeBicubicInto resizes src to (dstW, dstH) using Catmull-Rom and writes
// the flattened opaque result directly into dst starting at row dstY.
func resizeBicubicInto(dst *image.RGBA, dstY int, src image.Image, dstW, dstH int, scratch *resizeScratch, kc *kernelCache) {
	srcB := src.Bounds()
	srcW, srcH := srcB.Dx(), srcB.Dy()
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return
	}
	if srcW == dstW && srcH == dstH {
		blitFlattenInto(dst, dstY, src, dstW, dstH)
		return
	}

	// Non-opaque images use imaging's alpha-weighted Catmull-Rom so translucent
	// edges composite identically onto white without dark fringes.
	if !isKnownOpaqueImage(src) {
		resized := imaging.Resize(src, dstW, dstH, imaging.CatmullRom)
		blitFlattenInto(dst, dstY, resized, dstW, dstH)
		return
	}

	if scratch == nil {
		scratch = &resizeScratch{}
	}

	// Horizontal-only resize: write straight into dst without an intermediate buffer.
	if srcH == dstH {
		xKernels := kc.get(dstW, srcW)
		resizeOpaqueHorizToRGBA(dst, dstY, src, srcB, dstW, dstH, xKernels, scratch)
		return
	}

	// Vertical-only resize: build RGB buffer directly from source rows then vertical pass.
	if srcW == dstW {
		yKernels := kc.get(dstH, srcH)
		tmp := scratch.ensureTmpRGB(dstW, srcH)
		tmpStride := dstW * 3
		for y := 0; y < srcH; y++ {
			loadOpaqueRowRGB(src, srcB, y, tmp[y*tmpStride:(y+1)*tmpStride])
		}
		resizeOpaqueVertFromRGB(dst, dstY, tmp, dstW, dstH, yKernels, scratch)
		return
	}

	// Full 2D separable Catmull-Rom: horizontal pass -> compact RGB tmp -> row-major vertical pass into dst.
	xKernels := kc.get(dstW, srcW)
	yKernels := kc.get(dstH, srcH)
	tmp := scratch.ensureTmpRGB(dstW, srcH)
	resizeOpaqueHorizToRGB(tmp, src, srcB, dstW, srcH, xKernels, scratch)
	resizeOpaqueVertFromRGB(dst, dstY, tmp, dstW, dstH, yKernels, scratch)
}

func resizeOpaqueHorizToRGB(tmp []uint8, src image.Image, srcB image.Rectangle, dstW, srcH int, xKernels []fixedKernel, scratch *resizeScratch) {
	srcW := srcB.Dx()
	tmpStride := dstW * 3

	// Direct zero-copy source-row path for *image.RGBA and *image.NRGBA.
	switch im := src.(type) {
	case *image.RGBA:
		for y := 0; y < srcH; y++ {
			sOff := im.PixOffset(srcB.Min.X, srcB.Min.Y+y)
			sRow := im.Pix[sOff : sOff+srcW*4]
			dRow := tmp[y*tmpStride : (y+1)*tmpStride]
			_ = sRow[srcW*4-1]
			_ = dRow[tmpStride-1]
			for x, doff := 0, 0; x < dstW; x, doff = x+1, doff+3 {
				k := xKernels[x]
				var r, g, b int32
				off := k.start * 4
				for _, w := range k.taps {
					r += int32(sRow[off]) * w
					g += int32(sRow[off+1]) * w
					b += int32(sRow[off+2]) * w
					off += 4
				}
				dRow[doff] = clampU8((r + resampleHalf) >> resampleShift)
				dRow[doff+1] = clampU8((g + resampleHalf) >> resampleShift)
				dRow[doff+2] = clampU8((b + resampleHalf) >> resampleShift)
			}
		}
		return
	case *image.NRGBA:
		for y := 0; y < srcH; y++ {
			sOff := im.PixOffset(srcB.Min.X, srcB.Min.Y+y)
			sRow := im.Pix[sOff : sOff+srcW*4]
			dRow := tmp[y*tmpStride : (y+1)*tmpStride]
			_ = sRow[srcW*4-1]
			_ = dRow[tmpStride-1]
			for x, doff := 0, 0; x < dstW; x, doff = x+1, doff+3 {
				k := xKernels[x]
				var r, g, b int32
				off := k.start * 4
				for _, w := range k.taps {
					r += int32(sRow[off]) * w
					g += int32(sRow[off+1]) * w
					b += int32(sRow[off+2]) * w
					off += 4
				}
				dRow[doff] = clampU8((r + resampleHalf) >> resampleShift)
				dRow[doff+1] = clampU8((g + resampleHalf) >> resampleShift)
				dRow[doff+2] = clampU8((b + resampleHalf) >> resampleShift)
			}
		}
		return
	}

	rowRGB := scratch.ensureRowRGB(srcW)
	for y := 0; y < srcH; y++ {
		loadOpaqueRowRGB(src, srcB, y, rowRGB)
		dRow := tmp[y*tmpStride : (y+1)*tmpStride]
		_ = rowRGB[srcW*3-1]
		_ = dRow[tmpStride-1]
		for x, doff := 0, 0; x < dstW; x, doff = x+1, doff+3 {
			k := xKernels[x]
			var r, g, b int32
			off := k.start * 3
			for _, w := range k.taps {
				r += int32(rowRGB[off]) * w
				g += int32(rowRGB[off+1]) * w
				b += int32(rowRGB[off+2]) * w
				off += 3
			}
			dRow[doff] = clampU8((r + resampleHalf) >> resampleShift)
			dRow[doff+1] = clampU8((g + resampleHalf) >> resampleShift)
			dRow[doff+2] = clampU8((b + resampleHalf) >> resampleShift)
		}
	}
}

func resizeOpaqueHorizToRGBA(dst *image.RGBA, dstY int, src image.Image, srcB image.Rectangle, dstW, dstH int, xKernels []fixedKernel, scratch *resizeScratch) {
	srcW := srcB.Dx()
	rowRGB := scratch.ensureRowRGB(srcW)
	for y := 0; y < dstH; y++ {
		loadOpaqueRowRGB(src, srcB, y, rowRGB)
		dOff := dst.PixOffset(0, dstY+y)
		dRow := dst.Pix[dOff : dOff+dstW*4]
		_ = rowRGB[srcW*3-1]
		_ = dRow[dstW*4-1]
		for x, doff := 0, 0; x < dstW; x, doff = x+1, doff+4 {
			k := xKernels[x]
			var r, g, b int32
			off := k.start * 3
			for _, w := range k.taps {
				r += int32(rowRGB[off]) * w
				g += int32(rowRGB[off+1]) * w
				b += int32(rowRGB[off+2]) * w
				off += 3
			}
			dRow[doff] = clampU8((r + resampleHalf) >> resampleShift)
			dRow[doff+1] = clampU8((g + resampleHalf) >> resampleShift)
			dRow[doff+2] = clampU8((b + resampleHalf) >> resampleShift)
			dRow[doff+3] = 255
		}
	}
}

func resizeOpaqueVertFromRGB(dst *image.RGBA, dstY int, tmp []uint8, dstW, dstH int, yKernels []fixedKernel, scratch *resizeScratch) {
	tmpStride := dstW * 3
	accR, accG, accB := scratch.ensureAcc(dstW)
	_ = accR[dstW-1]
	_ = accG[dstW-1]
	_ = accB[dstW-1]

	for y := 0; y < dstH; y++ {
		k := yKernels[y]
		clear(accR)
		clear(accG)
		clear(accB)
		for ti, w := range k.taps {
			sy := k.start + ti
			sRow := tmp[sy*tmpStride : (sy+1)*tmpStride]
			_ = sRow[tmpStride-1]
			for x, soff := 0, 0; x < dstW; x, soff = x+1, soff+3 {
				accR[x] += int32(sRow[soff]) * w
				accG[x] += int32(sRow[soff+1]) * w
				accB[x] += int32(sRow[soff+2]) * w
			}
		}

		dOff := dst.PixOffset(0, dstY+y)
		dRow := dst.Pix[dOff : dOff+dstW*4]
		_ = dRow[dstW*4-1]
		for x, doff := 0, 0; x < dstW; x, doff = x+1, doff+4 {
			dRow[doff] = clampU8((accR[x] + resampleHalf) >> resampleShift)
			dRow[doff+1] = clampU8((accG[x] + resampleHalf) >> resampleShift)
			dRow[doff+2] = clampU8((accB[x] + resampleHalf) >> resampleShift)
			dRow[doff+3] = 255
		}
	}
}
