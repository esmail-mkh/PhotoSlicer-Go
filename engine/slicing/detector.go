package slicing

import (
	"image"
	"math"
	"sort"
)

type bandedRowAccessor struct {
	img    image.Image
	rgba   *image.RGBA
	minX   int
	minY   int
	width  int
	height int
	rowBuf []uint8
}

func newBandedRowAccessor(img image.Image) *bandedRowAccessor {
	b := img.Bounds()
	rgba, _ := img.(*image.RGBA)
	return &bandedRowAccessor{
		img:    img,
		rgba:   rgba,
		minX:   b.Min.X,
		minY:   b.Min.Y,
		width:  b.Dx(),
		height: b.Dy(),
	}
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func rgbaGrayAt(pix []uint8, off int) uint8 {
	// Convert to 8-bit grayscale matching PIL's convert('L'): (r*299 + g*587 + b*114) / 1000
	return uint8((uint32(pix[off])*299 + uint32(pix[off+1])*587 + uint32(pix[off+2])*114) / 1000)
}

func (a *bandedRowAccessor) isRowUniform(row, ignorablePixels, threshold int) bool {
	if row < 0 || row >= a.height || a.width <= ignorablePixels*2+1 {
		return false
	}

	n := a.width - ignorablePixels*2
	if a.rgba != nil {
		off := a.rgba.PixOffset(a.minX+ignorablePixels, a.minY+row)
		pix := a.rgba.Pix[off : off+n*4 : off+n*4]

		g0 := rgbaGrayAt(pix, 0)
		if n > 8 {
			mid := n / 2
			q1 := n / 4
			q3 := 3 * n / 4
			if absDiffU8(rgbaGrayAt(pix, 4), g0) > threshold ||
				absDiffU8(rgbaGrayAt(pix, mid*4), rgbaGrayAt(pix, (mid-1)*4)) > threshold ||
				absDiffU8(rgbaGrayAt(pix, q1*4), rgbaGrayAt(pix, (q1-1)*4)) > threshold ||
				absDiffU8(rgbaGrayAt(pix, q3*4), rgbaGrayAt(pix, (q3-1)*4)) > threshold {
				return false
			}
		}

		minVal, maxVal := g0, g0
		prev := g0
		for i := 1; i < n; i++ {
			v := rgbaGrayAt(pix, i*4)
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
			if int(maxVal)-int(minVal) > threshold {
				return false
			}
			if absDiffU8(v, prev) > threshold {
				return false
			}
			prev = v
		}
		return true
	}

	// Fallback for non-RGBA image.Image implementations: convert only the
	// inspected span of the requested row into a reused scratch buffer.
	if cap(a.rowBuf) < n {
		a.rowBuf = make([]uint8, n)
	}
	span := a.rowBuf[:n]
	actualY := a.minY + row
	startX := a.minX + ignorablePixels
	for i := 0; i < n; i++ {
		c := a.img.At(startX+i, actualY)
		r32, g32, b32, _ := c.RGBA()
		gray := (uint32(r32>>8)*299 + uint32(g32>>8)*587 + uint32(b32>>8)*114) / 1000
		span[i] = uint8(gray)
	}

	if n > 8 {
		mid := n / 2
		q1 := n / 4
		q3 := 3 * n / 4
		if absDiffU8(span[1], span[0]) > threshold ||
			absDiffU8(span[mid], span[mid-1]) > threshold ||
			absDiffU8(span[q1], span[q1-1]) > threshold ||
			absDiffU8(span[q3], span[q3-1]) > threshold {
			return false
		}
	}

	minVal, maxVal := span[0], span[0]
	for i := 1; i < n; i++ {
		v := span[i]
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		if int(maxVal)-int(minVal) > threshold {
			return false
		}
		if absDiffU8(v, span[i-1]) > threshold {
			return false
		}
	}
	return true
}

func isRowUniform(accessor *bandedRowAccessor, row, width, ignorablePixels, threshold int) bool {
	return accessor.isRowUniform(row, ignorablePixels, threshold)
}

// FindSafeCutPoints locates safe horizontal cut lines (e.g. gutters between panels)
// using on-demand banded window inspection and vertical neighborhood checks.
func FindSafeCutPoints(img image.Image, slicesCount float64) []int {
	b := img.Bounds()
	width := b.Dx()
	height := b.Dy()

	if height == 0 || slicesCount <= 0 {
		return nil
	}

	splitHeight := int(float64(height) / slicesCount)
	if splitHeight < 50 {
		var evenCuts []int
		for i := 1; i < int(slicesCount); i++ {
			evenCuts = append(evenCuts, int(float64(height*i)/slicesCount))
		}
		evenCuts = append(evenCuts, height)
		return evenCuts
	}

	accessor := newBandedRowAccessor(img)

	scanStep := 5
	ignorablePixels := int(float64(width) * 0.03)
	if ignorablePixels < 15 {
		ignorablePixels = 15
	}
	sensitivity := 90
	threshold := int(255.0 * (1.0 - (float64(sensitivity) / 100.0)))
	lastRow := height

	verticalCheckOffsets := []int{-25, -15, -8, 8, 15, 25}

	sliceLocations := []int{0}
	row := splitHeight
	moveUp := true

	for row < lastRow {
		canSlice := isRowUniform(accessor, row, width, ignorablePixels, threshold)

		if canSlice {
			for _, offset := range verticalCheckOffsets {
				checkRow := row + offset
				if checkRow >= 0 && checkRow < lastRow {
					if !isRowUniform(accessor, checkRow, width, ignorablePixels, threshold) {
						canSlice = false
						break
					}
				}
			}
		}

		if canSlice {
			sliceLocations = append(sliceLocations, row)
			row += splitHeight
			moveUp = true
			continue
		}

		if float64(row-sliceLocations[len(sliceLocations)-1]) <= 0.4*float64(splitHeight) {
			row = sliceLocations[len(sliceLocations)-1] + splitHeight
			moveUp = false
		}

		if moveUp {
			row -= scanStep
			if row <= sliceLocations[len(sliceLocations)-1] {
				row = sliceLocations[len(sliceLocations)-1] + scanStep
				moveUp = false
			}
			continue
		}

		// When scanning downwards past splitHeight, limit to 15% tolerance window
		lastCut := sliceLocations[len(sliceLocations)-1]
		maxDownward := lastCut + int(float64(splitHeight)*1.15)
		if row >= maxDownward {
			sliceLocations = append(sliceLocations, lastCut+splitHeight)
			row = lastCut + splitHeight + splitHeight
			moveUp = true
			continue
		}

		row += scanStep
	}

	if sliceLocations[len(sliceLocations)-1] != lastRow {
		sliceLocations = append(sliceLocations, lastRow)
	}

	// Deduplicate & sort
	locMap := make(map[int]bool)
	var uniqueLocs []int
	for _, l := range sliceLocations {
		if !locMap[l] {
			locMap[l] = true
			uniqueLocs = append(uniqueLocs, l)
		}
	}
	sort.Ints(uniqueLocs)

	minHeight := 10
	var validatedCuts []int
	validatedCuts = append(validatedCuts, uniqueLocs[0])
	for i := 1; i < len(uniqueLocs); i++ {
		if uniqueLocs[i]-validatedCuts[len(validatedCuts)-1] >= minHeight {
			validatedCuts = append(validatedCuts, uniqueLocs[i])
		}
	}

	if len(validatedCuts) == 0 {
		validatedCuts = []int{0, height}
	} else if validatedCuts[len(validatedCuts)-1] != height {
		if len(validatedCuts) == 1 || height-validatedCuts[len(validatedCuts)-1] >= minHeight {
			validatedCuts = append(validatedCuts, height)
		} else {
			validatedCuts[len(validatedCuts)-1] = height
		}
	}

	// Fallback to even cuts if no safe cut points were found
	if len(validatedCuts) <= 2 && slicesCount > 1 {
		evenCuts := []int{0}
		for i := 1; i < int(math.Ceil(slicesCount)); i++ {
			cp := int(float64(height*i) / slicesCount)
			if cp > 0 && cp < height {
				evenCuts = append(evenCuts, cp)
			}
		}
		evenCuts = append(evenCuts, height)
		validatedCuts = evenCuts
	}

	return validatedCuts[1:]
}

// CapSliceGaps ensures the distance between two consecutive cuts does not exceed maxHeight.
// Gaps exceeding maxHeight are subdivided evenly into balanced slices.
func CapSliceGaps(cutPoints []int, maxHeight int) []int {
	return CapSliceGapsWithTolerance(cutPoints, maxHeight, maxHeight)
}

// CapSliceGapsWithTolerance allows gaps up to toleranceMaxHeight (e.g. for safe gutters between panels).
// If a gap exceeds toleranceMaxHeight, it subdivides it into balanced slices <= maxHeight.
func CapSliceGapsWithTolerance(cutPoints []int, maxHeight, toleranceMaxHeight int) []int {
	if maxHeight <= 0 || len(cutPoints) == 0 {
		return cutPoints
	}
	if toleranceMaxHeight < maxHeight {
		toleranceMaxHeight = maxHeight
	}

	capped := []int{cutPoints[0]}
	for i := 1; i < len(cutPoints); i++ {
		cp := cutPoints[i]
		prev := capped[len(capped)-1]
		gap := cp - prev
		if gap <= toleranceMaxHeight {
			capped = append(capped, cp)
			continue
		}

		// Gap exceeds tolerance: divide gap evenly into balanced slices under maxHeight
		k := int(math.Ceil(float64(gap) / float64(maxHeight)))
		step := float64(gap) / float64(k)
		for s := 1; s < k; s++ {
			point := prev + int(math.Round(step*float64(s)))
			capped = append(capped, point)
		}
		capped = append(capped, cp)
	}
	return capped
}
