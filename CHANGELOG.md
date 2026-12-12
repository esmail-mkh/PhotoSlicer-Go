[🇮🇷 **فارسی**](#-فوتو-اسلایسر-نسخه-۵۷-چسباندن-۴-برابر-سریع‌تر-بنر-خودکار-چپتر-و-اجرای-آنی) | [🇬🇧 **English**](#-photoslicer-v57-4x-faster-stitching-auto-chapter-banners--instant-launch)

---

<div dir="rtl">

# 🚀 فوتو اسلایسر نسخه ۵.۷: چسباندن ۴ برابر سریع‌تر، بنر خودکار چپتر و اجرای آنی

**نسخه ۵.۷ منتشر شد!** این نسخه سرعت چسباندن و برش تصاویر را تا حدود **۴ برابر** افزایش می‌دهد، امکان افزودن خودکار **بنر ابتدا و انتهای چپتر** را اضافه می‌کند، مشکل صفحه مشکی هنگام اجرا را برطرف کرده و برنامه را در حدود نیم ثانیه بالا می‌آورد و چند بهبود کلیدی در آرشیو و نام‌گذاری می‌آورد.

### 🌟 تغییرات جدید (نسخه ۵.۷)

* **⚡ چسباندن و برش تا ۴ برابر سریع‌تر:**
  * اسکن مستقیم پیکسل‌های `RGBA` در تشخیص خطوط برش (بیش از ۳۰۰ برابر سریع‌تر با خروجی کاملاً یکسان).
  * ریسایزر اختصاصی سطری `Catmull-Rom` با نوشتن مستقیم روی بوم (Canvas) و بازاستفاده از بافرها.
  * دیکود سریع‌تر JPEG با `jpegn` (همراه با محافظت در برابر فایل‌های ناقص/خراب)، حذف کپی اضافه در تصاویر مات و بافردار کردن خروجی PDF.
* **🎞️ بنر خودکار ابتدا و انتهای چپتر (Intro / Outro):** انتخاب تصویر بنر شروع و/یا پایان (کریدیت) در تنظیمات و پریست‌ها با هم‌عرض‌سازی خودکار نسبت به چپتر؛ در دو حالت **صفحه جداگانه** (بدون افتادن واترمارک روی بنر) و **چسبیده به چپتر**، سازگار با `ZIP`، `CBZ`، `PDF`، `PSD` و حالت بدون چسباندن.
* **🚀 اجرای آنی بدون صفحه مشکی:** حذف تأخیر ۱ تا ۲ ثانیه‌ای صفحه مشکی هنگام باز شدن برنامه؛ پنجره و آیکون تسک‌بار هم‌زمان و با رابط کاربری کاملاً رندرشده در حدود نیم ثانیه ظاهر می‌شوند (بدون تأثیر روی شتاب‌دهی GPU در Real-ESRGAN).
* **🔢 شماره‌ی شروع قابل تنظیم برای نام فایل‌ها:** امکان شروع شماره‌گذاری خروجی‌ها از هر عدد دلخواه (از جمله `0`) در تنظیمات و پریست‌ها.
* **📦 بهبودهای آرشیو و درگ‌ودراپ:**
  * رفع مشکل Drag & Drop فایل و پوشه در ویندوز.
  * حفظ دقیق ترتیب صفحات زیرپوشه‌های داخل فایل ZIP، جداسازی پوشه استخراج آرشیوهای همنام (مثل `1.zip` و `1.cbz`)، پاک‌سازی خروجی‌های ناتمام هنگام خطا/توقف و گزارش آرشیوهای خراب در پردازش دسته‌ای.
* **🎨 بهبود جزئیات UI فارسی:** اصلاح فاصله متن از فلش دراپ‌داون‌ها در حالت راست‌به‌چپ (`RTL`) و رفع خطای 404 فونت.

---

# 🚀 فوتو اسلایسر نسخه ۵.۶: خروجی JPEG سبک‌تر، الگوی نام‌گذاری کلیک‌پذیر و رفع باگ‌ها

**نسخه ۵.۶ منتشر شد!** این نسخه خروجی JPEG را با جدول هافمن بهینه تا حدود ۱۳٪ سبک‌تر و انکود را حدود ۲.۵ برابر سریع‌تر می‌کند، متغیرهای الگوی نام‌گذاری را کلیک‌پذیر می‌کند و چند باگ رابط کاربری را برطرف می‌سازد.

### 🌟 تغییرات جدید (نسخه ۵.۶)

* **🗜️ JPEG سبک‌تر و سریع‌تر:** جدول‌های هافمن بهینه، حجم خروجی را حدود ۱۳٪ کم و سرعت انکود را حدود ۲.۵ برابر می‌کنند.
* **🖱️ الگوی نام‌گذاری کلیک‌پذیر:** در تنظیمات، با کلیک روی هر متغیر (`[number]`، `[folder]`، `[date]`، `[total]`) با فاصله‌ی مناسب به الگو اضافه می‌شود و پیش‌نمایش فوری به‌روز می‌شود.
* **🎚️ کیفیت پیش‌فرض ۹۵:** خروجی پیش‌فرض JPG حالا با کیفیت ۹۵ ذخیره می‌شود؛ تفاوت ظاهری ناچیز با حجم کمتر.
* **🌐 رفع باگ دکمه‌ی بروزرسانی:** متن دکمه در حالت فارسی ترجمه می‌شود و با کلیک، اندازه‌ی دکمه ثابت می‌ماند (پرش و خط اضافه حذف شد).
* **✨ انیمیشن لوگو و مصرف کمتر:** کلیک روی لوگو انیمیشن قیچی را اجرا می‌کند و هزینه‌ی رندر در حالت بیکار کاهش یافته است.

---

# 🚀 فوتو اسلایسر نسخه ۵.۵: صف کار، خروجی AVIF، واترمارک پنل‌محور و رابط جدید

**نسخه ۵.۵ منتشر شد!** این نسخه صف کار ماندگار برای پردازش پشت‌سرهم چند فصل، خروجی AVIF، موتور جدید بهبود کیفیت روی CPU، الگوریتم کاملاً تازه‌ی جانمایی واترمارک روی لبه‌ی پنل‌ها و بازطراحی گسترده‌ی رابط کاربری را همراه دارد.

### 🌟 تغییرات جدید (نسخه ۵.۵)

* **📋 صف کار (Job Queue):** چند پوشه، آرشیو یا PDF را از دکمه‌ی **Queue** به صف اضافه کنید تا یکی‌یکی و هرکدام با تنظیمات خودش (عرض، فرمت یا واترمارک متفاوت) اجرا شوند. ترتیب کارها را عوض کنید، کارهای متوقف یا ناموفق را دوباره اجرا کنید و بعد از راه‌اندازی مجدد برنامه از همان‌جا ادامه دهید. صف از دکمه‌ی شروع Workspace هم اجرا می‌شود و کارهای تمام‌شده با شروع کار جدید پاک می‌شوند.
* **🖼️ خروجی AVIF:** فرمت جدید خروجی با انکود سریع‌تر و مصرف رم کمتر؛ تعداد انکودهای هم‌زمان محدود شده تا حافظه پر نشود.
* **🧠 بازسازی و آپ‌اسکیل واقعی روی CPU:** موتور Fast Clean حالا بازسازی و بزرگ‌کردن ۲ برابری انجام می‌دهد و دانه‌ی کاغذ و تُن سایه‌ها (Screentone) را حفظ می‌کند.
* **✂️ واترمارک پنل‌محور (الگوریتم جدید):** واترمارک داخل پنل، چسبیده به زیر خط بالایی یا روی خط پایینی آن قرار می‌گیرد؛ گاترهای سفید و سیاه، کادرهای کشیده‌شده، پنل‌های محو‌شونده و گاترهای بافت‌دار تشخیص داده می‌شوند. از حباب گفتگو، خطوط طراحی، چهره و رنگ پوست دوری می‌کند و فقط وقتی لبه‌ی قابل‌استفاده‌ای نیست به فضای آزاد می‌رود. لبه‌ی راست آینه‌ی دقیق لبه‌ی چپ است و در حالت چند واترمارک، هرکدام مستقل در بخش عمودی خودش جانمایی می‌شود.
* **🪟 بازطراحی رابط کاربری:** نوار عنوان سفارشی با گوشه‌های گرد و نمایش زنده‌ی وضعیت، دکمه‌های بزرگ‌تر پنجره، لنز شیشه‌ای (Liquid Glass) روی تب‌ها، کنترل‌های تازه‌ی Workspace، نوار پیشرفت و نمای در حال اجرا.
* **📐 اندازه‌ی پنجره بر اساس مانیتور:** پنجره متناسب با مانیتوری که روی آن باز می‌شود اندازه می‌گیرد و چیدمان در همه‌ی اندازه‌ها یکسان می‌ماند.
* **✨ انیمیشن روان لوگو:** چرخش آیکون قیچی بدون پرش در پایان، همراه با حرکت «چیدن» قیچی.
* **🐛 رفع باگ‌ها:** پرش هنگام شروع برنامه، دکمه‌ی حداکثر‌سازی، اسکرول پریست‌ها و متن‌های ناقص فارسی در صف.

---

# 🚀 فوتو اسلایسر نسخه ۵.۴: پشتیبانی از PDF، بررسی خودکار آپدیت و بهینه‌سازی سرعت

**نسخه ۵.۴ منتشر شد!** این نسخه یک به‌روزرسانی بزرگ با پشتیبانی مستقیم از ورودی فایل‌های PDF، بررسی خودکار به‌روزرسانی‌ها از گیت‌هاب، پشتیبانی از فرمت تصویر JFIF، شتاب‌بخشی چشمگیر به چسباندن تصاویر، الگوریتم برش متعادل هوشمند، سیستم خودترمیمی پریست‌ها و پایداری در سطح سیستم‌عامل و رابط کاربری است.

### 🌟 تغییرات جدید (نسخه ۵.۴)

* **📄 پشتیبانی کامل از ورودی PDF (Single & Batch):** امکان انتخاب و پردازش مستقیم فایل‌های PDF برای استخراج تصاویر یا رندر صفحات باکیفیت بالا، در هر دو حالت تکی و دسته‌ای به همراه دیالوگ انتخاب فایل و برچسب‌های راهنما در UI.
* **⚡ افزایش چشمگیر سرعت چسباندن تصاویر (Stitching Performance):** بازنویسی بهینه و موازی‌سازی کپی بافرها جهت مونتاژ بلادرنگ و فوق‌سریع بوم تصاویر بلند وب‌تون و مانهوا با مصرف حداقل حافظه رم.
* **🔄 بررسی خودکار آپدیت با نشانگر زنده هدر:** بررسی خودکار نسخه‌های جدید از گیت‌هاب در پس‌زمینه (همراه با تست سریع DNS)، نشانگر تپنده و درخشان آپدیت روی بج نسخه در هدر برنامه، پالت بازشوی ۳-نقطه‌ای جمع‌وجور تم‌ها و برچسب اختصاصی وضعیت در بخش درباره ما.
* **🖼️ پشتیبانی از فرمت تصویر JFIF:** اضافه شدن کامل پسوند `.jfif` به موتور ورودی، اسکن دایرکتوری، اکسترکتور آرشیوها، خط لوله هوش مصنوعی و مسیر سریع تولید PDF.
* **🎮 تشخیص خودکار کارت گرافیک و VRAM:** مجهز به اسکنر مستقیم سخت‌افزاری DXGI جهت شناسایی کارت گرافیک و حافظه اختصاصی (VRAM >= 2GB) و انتخاب خودکار Real-ESRGAN یا Fast Clean همراه با دکمه Auto Detect در تنظیمات.
* **🛡️ سیستم خودترمیمی و پشتیبان‌گیری محافظت‌شده پریست‌ها:** بازیابی خودکار تنظیمات و پریست‌های کاربر از فایل `settings.json.bak` در صورت بروز هرگونه مشکل یا حذف ناخواسته، با حفاظت کامل در برابر بازنویسی با مقادیر خالی.
* **✂️ الگوریتم برش متعادل و حذف برش‌های بسیار ریز (Micro-Slice Prevention):** در نظر گرفتن تلورانس تا ۱۵٪ برای حاشیه‌های امن پنل‌ها (`CapSliceGapsWithTolerance`)، تقسیم مساوی و متقارن فاصله‌های بیش از حد بزرگ، افزایش کف ارتفاع برش به ۵۰۰ پیکسل و ادغام خودکار قطعات ریز انتهایی.
* **💾 امنیت دیسک و یکپارچگی فایل اکسپلورر:** نام‌گذاری زمان‌دار پوشه‌های خروجی با تاریخ و ساعت، تخلیه بافر به دیسک (`Sync`) پیش از بستن آرشیوهای ZIP و PDF، ارسال سیگنال `SHChangeNotify` به ویندوز جهت رفرش آنی اکسپلورر و رفع مشکل `/select` با مسیرهای حاوی فاصله.
* **⏱️ بهبودهای رابط کاربری و تایمر:** توقف (Freeze) دقیق زمان‌سنج پردازش در وضعیت Pause، همگام‌سازی انیمیشن پالس کلید شروع، و ایمن‌سازی کامل اعلان‌ها در برابر باگ‌های XSS.
* **📦 ارتقای خط لوله بیلد و چندسکویی:** نام‌گذاری نسخه‌دار فایل‌های باینری خروجی در ویندوز، لینوکس و مک، امضای مجدد خودکار بسته برنامه‌ مک (macOS Code Re-signing) و کامپایل با فلگ‌های بهینه‌سازی CGO.

---

# 🚀 فوتو اسلایسر نسخه ۵.۳: ارتقای واترمارک هوشمند و بهبود پایداری

**نسخه ۵.۳ منتشر شد!** این نسخه با ارتقای سیستم واترمارک هوشمند محتوا-محور، جلوگیری از تداخل با حباب‌های گفتگو، حفظ دقیق ابعاد اصلی تصاویر، و بهبود ذخیره‌سازی تنظیمات و پایداری عملکرد ارائه شده است.

### 🌟 تغییرات جدید (نسخه ۵.۳)

* **🧠 سیستم واترمارک هوشمند و محتوا-محور:** الگوریتم پیشرفته تشخیص کادرهای طراحی و جلوگیری دقیق از تداخل واترمارک با حباب‌های گفتگو.
* **📐 حفظ ابعاد اصلی تصویر در واترمارک:** رفع مشکل کوچک‌شدن ناخواسته تصویر و تثبیت رزولوشن دقیق هنگام درج واترمارک.
* **💾 پایداری تنظیمات و رفع مواردی از انکودینگ:** ذخیره‌سازی پایدار انتخاب موتور بهبود کیفیت (Fast Clean / Real-ESRGAN)، حفظ گزینه‌های پریست‌ها و رفع مشکل کاراکترهای ناسازگار (Mojibake).
* **🎮 تشخیص خودکار کارت گرافیک (GPU & VRAM):** شناسایی هوشمند سخت‌افزار گرافیکی سیستم در اولین اجرا و انتخاب خودکار مدل هوش مصنوعی Real-ESRGAN در صورت وجود کارت گرافیک قدرتمند (حداقل ۲ گیگابایت وی‌رم) یا Fast Clean در گرافیک‌های ضعیف/مجتمع، همراه با دکمه تشخیص خودکار در تنظیمات.
* **⚡ بهینه‌سازی رابط کاربری و رفع خطاهای اسکریپت:** رفع باگ‌های جزئی در فایل‌های فرانت‌اند و بهبود روانی عملکرد برنامه.

---

# 🚀 فوتو اسلایسر نسخه ۵.۲: بازنویسی کامل با Go و Wails v2

**نسخه ۵.۲ منتشر شد!** این نسخه یک بازنویسی بنیادین و اساسی از پایتون به زبان **Go 1.25+** و فریم‌ورک دسکتاپ **Wails v2** است که سرعتی خیره‌کننده، مصرف حافظه ناچیز و پکیج‌های اجرایی مستقل برای ویندوز، لینوکس و مک را به ارمغان آورده است.

### 🌟 تغییرات جدید (نسخه ۵.۲)

* **⚡ بازنویسی کامل و بومی به زبان Go:** پیاده‌سازی خط لوله موازی پردازش تصاویر با استفاده از گوروتین‌ها (Goroutines) و مخزن پردازش چندنخی (Worker Pools) با سرعتی ۲ تا ۳ برابر بیشتر در فشرده‌سازی، ریسایز و چسباندن.
* **💎 اجرای سبک و کاملاً مستقل (Zero Runtime Dependency):** حذف کامل پایتون؛ بدون نیاز به نصب هیچ‌گونه مفسر یا پیش‌نیاز، فایل اجرایی مستقل با حجم حدود ۱۵ تا ۲۰ مگابایت.
* **🌐 انتشار رسمی چندسکویی (Windows, Linux, macOS):** ساخت خودکار و ریلیز پکیج‌های بومی سیستم‌عامل‌های مختلف از طریق گیت‌هاب اکشنز (GitHub Actions).
* **⚡ دو موتور ارتقای کیفیت:** اضافه شدن موتور سریع و بهینه **Fast Clean (CPU)** برای نویزگیری بدون نیاز به کارت گرافیک، در کنار موتور قدرتمند هوش مصنوعی **Real-ESRGAN (GPU NCNN Vulkan)**.
* **💾 سیستم پیشرفته پریست‌ها با خروجی و ورودی JSON:** امکان Export و Import کامل تنظیمات در قالب فایل JSON جهت انتقال آسان بین سیستم‌ها، به همراه قابلیت ستاره‌دار کردن پریست پیش‌فرض برای راه‌اندازی برنامه.
* **🖼️ بازطراحی سیستم واترمارک:** پنل تنظیمات پیشرفته واترمارک با امکان انتخاب لبه (چپ یا راست)، فاصله حاشیه (Margin)، تعداد تکرار در هر قطعه و ذخیره در لایه‌های مجزا و قابل ویرایش در خروجی PSD.
* **📊 هماهنگی زنده نشانگر مراحل پردازش:** همگام‌سازی بلادرنگ نشانگرهای مراحل (Ready → Scan → Process → Watermark → Save → Done) و نوار پیشرفت جمع‌شونده همراه با شمارنده فایل‌ها، زمان سپری‌شده و تخمین زمان باقی‌مانده (ETA).
* **🔄 حالت No Stitch:** قابلیت پردازش، ریسایز، واترمارک و برش مجزای تصاویر بدون چسباندن اولیه آن‌ها به یکدیگر.
* **📦 انکودرهای بومی آرشیو:** تولید مستقیم و سریع فایل‌های فشرده ZIP، آرشیو کمیک CBZ، سند یکپارچه PDF و فایل‌های لایه‌باز PSD با انکودرهای بومی Go.

---

# 🚀 فوتو اسلایسر نسخه ۵.۱.۳: بهبود عملکرد، بهینه‌سازی و ارتقای هوش مصنوعی

**نسخه ۵.۱.۳ منتشر شد!** این نسخه شامل ارتقای چشمگیر الگوریتم‌های واترمارک هوشمند، بهینه‌سازی سرعت راه‌اندازی و مصرف حافظه، و استانداردسازی جامع کدهای هسته می‌باشد.

### 🌟 تغییرات جدید (نسخه ۵.۱.۳)

* **⚡ بهینه‌سازی سرعت بارگذاری و حافظه WebView2:** افزودن فلگ‌های بهینه‌سازی موتور کرومیوم جهت کاهش فرآیندهای اضافه پس‌زمینه و کاهش زمان راه‌اندازی اولیه.
* **🖼️ فشرده‌سازی گرافیک لودینگ (Splash Screen):** فشرده‌سازی و کاهش ۸۸.۶٪ حجم تصویر اسپلش برای سرعت بیشتر در باز شدن برنامه.
* **🧠 ارتقای الگوریتم واترمارک و تشخیص حباب گفتگو:**
  * محدودسازی دقیق نفوذ ماسک حباب‌های دیالوگ (Bubble Mask) به نواحی پس‌زمینه.
  * پیش‌محاسبه ستونی میزان سفیدی تصویر (Precomputed Column Whiteness) جهت افزایش سرعت تحلیل.
  * امتیازدهی هوشمند بر پایه روشنایی و کنتراست تصویر برای اولویت‌دادن به کادرهای هنری غنی به جای نواحی سفید خالی یا تاریک.
  * پاداش‌دهی به لبه‌های تمیز و هم‌تراز پنل‌ها و اعمال جریمه در صورت جابجایی ناخواسته از لبه‌های اصلی.
* **🤖 ارتقای ماژول هوش مصنوعی (AI Upscaler):** رد کردن خودکار تصاویر با ارتفاع کم (Short Images) جهت جلوگیری از پردازش غیرضروری و خطاهای احتمالی مدل.
* **📂 بهبود استخراج آرشیوها و مرتب‌سازی فایل‌ها:** مرتب‌سازی طبیعی دقیق‌تر (Natural Sorting) برای فایل‌های استخراج شده از ZIP، CBZ و PDF.
* **💻 استانداردسازی کدها و داکیومنت کامل:** بازنویسی کامل مطابق با استانداردهای PEP 8، رفع خطاهای فرمت‌بندی و مستندسازی انگلیسی ۱۰۰٪ توابع در `main.py` و `engine.py`.

---

# 🚀 فوتو اسلایسر نسخه ۵.۱: حرفه‌ای‌تر از همیشه

**نسخه ۵.۱ منتشر شد!** این آپدیت بزرگ شامل سیستم واترمارک‌گذاری هوشمند با تشخیص حباب‌های گفتگو، خروجی PSD با لایه‌های قابل ویرایش، و بهبودهای گسترده در رابط کاربری می‌باشد.

### 🌟 تغییرات جدید (نسخه ۵.۱)

* **🔍 نادیده‌گرفتن نویزها و ابزارهای حاشیه تصویر:** نادیده‌گرفتن هوشمند اسکرول‌بارها، لبه‌های اسکرین‌شات و نشانگرهای برنامه‌های ریدر هنگام اسکن خطوط برش، جهت تشخیص دقیق فضاهای خالی بین پنل‌ها.
* **🛡️ لایه ایمنی سقف ارتفاع و جلوگیری از خطای `broken data stream`:** محدودسازی خودکار ارتفاع تمام قطعات برش به سقف مجاز فرمت (۶۵,۵۰۰ پیکسل برای JPG) و افزودن حالت Fallback برای تصاویر بدون خط برش جهت جلوگیری از هرگونه خطای ذخیره‌سازی.
* **🖼️ سیستم واترمارک هوشمند:** افزودن سیستم واترمارک‌گذاری آگاه از طرح‌بندی که به طور خودکار مرزهای پنل‌ها را تشخیص می‌دهد.
* **💬 جلوگیری از تداخل با حباب‌های گفتگو:** واترمارک‌ها با استفاده از الگوریتم‌های پیشرفته هرگز روی حباب‌های دیالوگ قرار نمی‌گیرند.
* **📐 اندازه‌گیری با وضوح اصلی PNG:** استفاده از رزولوشن اصلی PNG برای واترمارک‌های شفاف و باکیفیت.
* **📝 الگوی نام‌گذاری پیشرفته:** امکان تعریف تمپلیت‌های دلخواه برای نام فایل‌های خروجی با راهنمای بصری.
* **📂 خروجی PSD لایه‌بندی شده:** خروجی PSD با لایه‌های واترمارک قابل ویرایش در فتوشاپ.
* **⚡ بهبود سرعت واترمارک:** افزایش چشمگیر سرعت عملیات واترمارک‌گذاری.
* **🎨 رفع فلش تم در هنگام راه‌اندازی:** جلوگیری از چشمک زدن تم هنگام اجرای برنامه.
* **🎞️ انیمیشن نام پریست‌ها:** نام پریست‌ها هنگام overflow با انیمیشن نمایش داده می‌شوند.
* **🔧 رفع باگ‌های متعدد:** رفع مشکل پس‌زمینه سیاه در خروجی PSD، رفع باگ تب About Us، رفع مشکل پریست‌ها و موارد دیگر.

---

# 🚀 فوتو اسلایسر نسخه ۵.۰: تحول در طراحی

**نسخه ۵.۰ منتشر شد!** یک تحول بزرگ در رابط کاربری با تمرکز روی شیشه‌ای‌سازی واقعی، درگ‌اند‌دراپ، و بهبودهای اساسی.

### 🌟 تغییرات جدید (نسخه ۵.۰)

* **📂 پشتیبانی از درگ‌اند‌دراپ:** پوشه‌ها را مستقیماً روی برنامه بکشید و رها کنید با انیمیشن drop zone.
* **💎 شیشه‌ای‌سازی واقعی تب‌ها:** تب‌ها با افکت شیشه‌ای واقعی و نشان‌گر لغزنده (sliding glass pill).
* **📊 نوار پیشرفت جمع‌شونده:** نوار پیشرفت فضای کاری با قابلیت جمع شدن خودکار.
* **🔔 دکمه قطع و وصل اعلان:** امکان قطع و وصل صدا و نوتیفیکیشن.
* **🛡️ رفع فریز UI:** رفع مشکل قفل شدن رابط کاربری هنگام بروز خطا.
* **🔄 رفع مشکل Pause در حالت Single:** رفع باگ توقف و ادامه در حالت تکی.
* **📝 بهبود برچسب نوار پیشرفت:** نمایش "Status" در حالت تکی به جای "Current".
* **🔧 رفع همپوشانی منوی Format:** رفع مشکل تداخل منوی کشویی فرمت.
* **✨ بهبود آیکون‌ها:** ممیزی و بهبود تمام آیکون‌های برنامه.

---

# 🚀 فوتو اسلایسر نسخه ۴.۵: قدرت شخصی‌سازی

**نسخه ۴.۵ منتشر شد!** در این نسخه تمرکز ما روی شخصی‌سازی بی‌نظیر برنامه با تم‌های سفارشی، تنظیمات پیشرفته و بهبود تجربه کاربری بوده است.

### 🌟 تغییرات جدید (نسخه ۴.۵)

* **🎨 ویرایشگر تم اختصاصی:** تم دلخواه خود را با چرخه رنگ زنده، شبکه ۱۰×۱۰، و لغزنده اشباع بسازید.
* **🌈 کنتراست تطبیقی:** رنگ‌های متون به طور خودکار با روشنایی تم تنظیم می‌شوند.
* **⚙️ تب تنظیمات:** پنل تنظیمات اختصاصی با قابلیت تعیین محل ذخیره‌سازی.
* **🖼️ بهبود ویرایشگر رنگ:** پیش‌نمایش زنده چرخه رنگ، grid ۱۰×۱۰، و تجربه دو-مداله.
* **✨ شیشه‌ای‌سازی مودال‌ها:** طراحی شیشه‌ای با glow و دکمه‌های حرفه‌ای برای مودال‌ها.
* **📊 نوار پیشرفت جمع‌شونده:** فضای کاری بهینه با قابلیت جمع شدن نوار پیشرفت.
* **🔄 رفع همپوشانی منوها:** رفع مشکل تداخل منوی کشویی Format.
* **🔧 تب About Us بهبودیافته:** کارت‌های شیشه‌ای با هایلایت ویژگی‌ها.
* **🌐 ترجمه‌های فارسی کامل:** اضافه شدن ترجمه‌های از قلم افتاده برای Version و Python.
* **📏 مدیریت محدودیت WEBP:** پشتیبانی از سایز ۱۶۳۸۳ پیکسل در فرمت WebP.
* **🔢 بهینه‌سازی تب‌ها:** تب‌های شیشه‌ای واقعی با نشان‌گر لغزنده.

---

# 🚀 فوتو اسلایسر نسخه ۴.۴: خروجی‌های جدید

**نسخه ۴.۴ منتشر شد!** در این نسخه پشتیبانی از فرمت CBZ، سیستم پریست‌ها و بازطراحی بخش آدرس دایرکتوری اضافه شده است.

### 🌟 تغییرات جدید (نسخه ۴.۴)

* **📚 پشتیبانی از CBZ:** افزودن فرمت خروجی CBZ (Comic Book Zip) برای کتابخانه‌های کمیک.
* **🔄 بازطراحی UI خروجی:** بازطراحی کامل بخش انتخاب فرمت خروجی.
* **💾 سیستم پریست‌ها:** ذخیره و بارگذاری تنظیمات کامل برای استفاده مجدد سریع.
* **⏹️ توقف کامل فرآیند:** افزودن گزینه توقف کامل (Full Stop) برای پردازش.
* **📁 بازطراحی بخش آدرس:** بخش انتخاب دایرکتوری بهبود یافته با طراحی جدید.
* **🔧 رفع باگ WebP:** رفع محدودیت سایز در فرمت WebP.

---

### 📥 دانلود و نصب

فایل **ZIP** آخرین نسخه را از صفحه [Releases](https://github.com/esmail-mkh/PhotoSlicer-Go/releases/latest) دانلود کنید، اکسترکت کنید و `PhotoSlicer.exe` را اجرا کنید. لذت ببرید!

</div>

---

# 🚀 PhotoSlicer v5.7: 4x Faster Stitching, Auto Chapter Banners & Instant Launch

**Version 5.7 is here!** This release speeds up image stitching and slicing by roughly **4x**, adds automatic **Intro / Outro Chapter Banners**, eliminates the startup black screen with an ~0.55s launch, adds configurable starting output numbers, and fixes several archive and drag-and-drop issues.

### 🌟 What's New (v5.7)

* **⚡ ~4x Faster Stitching & Slicing:**
  * Zero-allocation direct `*image.RGBA` scanning in `FindSafeCutPoints` (300x+ faster with bit-exact cut points).
  * Custom row-major fixed-point `Catmull-Rom` resizer with pooled per-worker buffers, cached kernels, and direct-to-canvas blitting.
  * Faster native `jpegn` JPEG decoding with trailing-EOI validation, skipped redundant flattening for opaque/watermarked JPEG slices, and buffered PDF writes.
* **🎞️ Automatic Intro & Outro Chapter Banners:** Configure optional start cover and end credits images per preset with automatic width matching to each chapter. Supports **Separate Page** mode (keeps banners clean without chapter watermarks) and **Stitch with Chapter** mode across folder, `ZIP`, `CBZ`, `PDF`, `PSD`, and No-Stitch workflows.
* **🚀 Instant Launch Without Black Screen:** Eliminates the 1–2s black startup screen on Windows by removing WebView2 UI GPU cold-start latency and revealing the window and taskbar button together once the first frame is painted (~0.55s; Real-ESRGAN Vulkan GPU acceleration is unaffected).
* **🔢 Configurable Output Starting Number:** Start slice/page numbering from any number (including `0`) in Settings and presets.
* **📦 Archive & Drag-and-Drop Fixes:**
  * Restored drag-and-drop path resolution on Windows.
  * Preserved subfolder page ordering inside ZIP archives, isolated same-name archive extractions (e.g. `1.zip` and `1.cbz`), cleaned up failed/stopped outputs automatically, and reported broken batch archives clearly.
* **🎨 UI Polish:** Improved RTL/LTR dropdown arrow spacing for Persian labels and fixed a missing font 404.

---

# 🚀 PhotoSlicer v5.6: Smaller JPEG Output, Clickable Filename Placeholders & Fixes

**Version 5.6 is here!** This release makes JPEG output roughly 13% smaller with about 2.5x faster encoding via optimal Huffman tables, makes the filename pattern placeholders clickable, and fixes a few UI issues.

### 🌟 What's New (v5.6)

* **🗜️ Smaller, Faster JPEG:** Optimal Huffman tables cut output size by about 13% and speed up encoding by roughly 2.5x.
* **🖱️ Clickable Filename Placeholders:** In Settings, click any placeholder (`[number]`, `[folder]`, `[date]`, `[total]`) to add it to the pattern with the right spacing; the preview updates instantly.
* **🎚️ Default Quality 95:** New JPG output defaults to quality 95 — visually near-identical with smaller files.
* **🌐 Update Pill Fix:** The update button is now localized in Persian and keeps a fixed size when clicked, so it no longer shifts or adds a line.
* **✨ Logo Animation & Lower Idle Cost:** Clicking the logo plays the scissors animation, and idle rendering costs less.

---

# 🚀 PhotoSlicer v5.5: Job Queue, AVIF Output, Panel-Edge Watermark & New UI

**Version 5.5 is here!** This release brings a persistent job queue for running several chapters back to back, AVIF output, a new CPU restore engine, a completely new panel-edge watermark placement algorithm, and a broad UI redesign.

### 🌟 What's New (v5.5)

* **📋 Job Queue:** Line up several folders, archives or PDFs from the **Queue** button and run them one after another, each with the settings it was added with (different width, format or watermark per job). Reorder waiting jobs, re-run stopped or failed ones, and pick up where you left off after a restart. The queue also starts from the Workspace start button, and finished jobs are cleared when something new begins.
* **🖼️ AVIF Output:** New output format with much faster encoding and a lighter memory footprint; concurrent encodes are bounded to prevent RAM exhaustion.
* **🧠 Real Restore & 2x Upscale on CPU:** The Fast Clean engine now restores and upscales 2x while keeping paper grain and screentone tone.
* **✂️ Panel-Edge Watermark (new algorithm):** The watermark goes inside a panel, flush under its top line or over its bottom line. White and black gutters, drawn borders, faded panels and textured gutters are all recognised. It steers clear of speech bubbles, line art, faces and skin tones and only falls back to free space when no usable panel edge exists. The right edge is the exact mirror of the left, and with several watermarks per slice each one is placed independently inside its own vertical segment.
* **🪟 UI Redesign:** Custom rounded title bar with live status, larger window buttons, a liquid-glass hover lens on the tab bar, and redesigned Workspace controls, progress bar and running view.
* **📐 Monitor-Aware Window Size:** The window is sized for the monitor it opens on, and the layout stays identical at every size.
* **✨ Smoother Logo Animation:** The scissors logo spin no longer snaps at the end and now snips as it turns.
* **🐛 Fixes:** Startup flicker, maximise button, presets scroll, and unfinished Persian wording in the queue.

---

# 🚀 PhotoSlicer v5.4: PDF Input, Auto-Updates & Performance

**Version 5.4 is here!** This major release introduces native PDF input support for single and batch workflows, an in-app automatic release update checker, JFIF image support, heavily optimized image stitching pipeline, balanced smart slicing heuristics, self-healing preset protection, and system-level file explorer integration.

### 🌟 What's New (v5.4)

* **📄 Native PDF Input Support (Single & Batch):** Directly process and extract images from PDF documents in both Single Mode and Batch Mode, featuring dedicated file picker dialogs and UI inspection badges.
* **⚡ Blazing Fast Image Stitching:** High-performance parallel buffer copying for instant assembling of ultra-tall manhwa canvas strips with minimal RAM usage.
* **🔄 Automatic In-App Release Checker:** Background detection of new GitHub releases with a pulsating interactive header badge, compact 3-dot theme dropdown palette, and About Us status pill with direct release links.
* **🖼️ JFIF Format Support:** Full integration of `.jfif` images across directory scanning, batch processing, AI enhancement staging, and PDF generation fast paths.
* **🎮 GPU & VRAM Auto-Detection:** Direct DXGI hardware adapter inspection to identify dedicated GPU memory (>=2GB VRAM) and automatically pick between Real-ESRGAN and Fast Clean CPU, with an on-demand Auto Detect button in Settings.
* **🛡️ Self-Healing Settings & Protected Backup:** Automatic recovery from `settings.json.bak` upon missing or corrupted configurations, with strict guardrails preventing backup overwrites with empty presets.
* **✂️ Balanced Slicing & Micro-Slice Elimination:** 15% gutter tolerance for safe margins, even and symmetric subdivision of oversized gaps, higher minimum slice threshold (500px), and automatic trailing slice coalescing.
* **💾 Output Safety & Shell Integration:** Datetime-stamped multi-run output directories, atomic folder reservation, disk sync before closing archives, Windows `SHChangeNotify` integration for instantaneous file explorer updates, and spaces-in-path support for `/select`.
* **⏱️ UI Polish & Timer Accuracy:** Freezes elapsed processing timers accurately on pause, scopes button pulse glow strictly to ready/paused states, and hardens notifications against XSS.
* **📦 Cross-Platform Build Automation:** Versioned binary naming across Wails and GitHub Actions artifacts, automated macOS app bundle code re-signing, and CGO -O3 compiler optimization flags.

---

# 🚀 PhotoSlicer v5.3: Content-Aware Watermarking & Stability

**Version 5.3 is here!** This release brings advanced content-aware smart watermarking with speech bubble detection, strict preservation of original image dimensions, enhanced settings persistence, and overall stability polish.

### 🌟 What's New (v5.3)

* **🧠 Content-Aware Smart Watermarking:** Advanced panel edge detection and intelligent speech bubble avoidance for pristine watermark placement.
* **📐 Native Image Dimension Preservation:** Fixed unexpected image downscaling during watermarking, guaranteeing exact source resolution retention.
* **💾 Robust Settings & Presets Persistence:** Reliable persistence of enhancement engine selection (Fast Clean / Real-ESRGAN), full preservation of preset options, and resolution of text encoding/mojibake issues.
* **🎮 Automatic GPU & VRAM Detection:** Smart hardware detection on initial startup to automatically select Real-ESRGAN AI upscaling when a dedicated GPU (>= 2GB VRAM) is present, falling back to Fast Clean (CPU) on integrated graphics, with an on-demand Auto Detect button in Settings.
* **⚡ Frontend Polish & Bug Fixes:** Eliminated minor script syntax issues and enhanced UI stability.

---

# 🚀 PhotoSlicer v5.2: Complete Rewrite in Go & Wails v2

**Version 5.2 is here!** A ground-up rewrite from Python into **Go 1.25+** and **Wails v2**, bringing 2x–3x faster performance, ultra-lightweight memory footprint, and true cross-platform standalone binaries for Windows, Linux, and macOS without any runtime dependencies.

### 🌟 What's New (v5.2)

* **⚡ Native Go Architecture:** High-speed multi-threaded pipeline powered by Go goroutines and worker pools for 2x–3x faster image processing, resizing, and encoding.
* **💎 Ultra-Lightweight Standalone Binary:** Completely eliminates Python and external runtime requirements; compact single-binary distribution (~15–20 MB).
* **🌐 Full Multi-Platform Releases:** Official automated release builds for **Windows (x64)**, **Linux (x64)**, and **macOS (x64/ARM)** via GitHub Actions CI/CD.
* **⚡ Dual Enhancement Engines:** Introduces the ultra-fast **Fast Clean (CPU)** filter for rapid multi-core denoising alongside **Real-ESRGAN (GPU NCNN Vulkan)** AI upscaling.
* **💾 Advanced Presets with JSON Import/Export:** Export and import full app configurations as JSON, plus set favorite/starred default presets that load on startup.
* **🖼️ Revamped Smart Watermark Controls:** Configurable placement edges (left/right), pixel edge margins, repeated instance counts per slice, and editable layer preservation in PSD exports.
* **📊 Synchronized Pipeline & UI Telemetry:** Real-time step progression (Ready → Scan → Process → Watermark → Save → Done), live ETA, elapsed timer, processed file counters, and current filename display.
* **🔄 No-Stitch Processing Mode:** Option to process, enhance, slice, and watermark individual chapter images without stitching them into a vertical continuous strip.
* **📦 Native Archive & Document Encoders:** High-performance pure-Go encoders for ZIP, CBZ, PDF, and layered PSD containers.

---

# 🚀 PhotoSlicer v5.1.3: Performance, Heuristics & Core Polish

**Version 5.1.3 is here!** This release brings advanced smart watermarking heuristics, WebView2 startup and memory optimizations, AI upscaler enhancements, and complete PEP 8 standardization.

### 🌟 What's New (v5.1.3)

* **⚡ WebView2 Startup & Memory Optimizations:** Configured Chromium optimization arguments to eliminate unnecessary background tasks and reduce initial launch overhead.
* **🖼️ Splash Screen Compression:** Compressed and optimized the splash screen image by 88.6% for snappy application startup.
* **🧠 Advanced Smart Watermark Heuristics:**
  * Constrained speech bubble mask propagation to prevent background leakage.
  * Precomputed column whiteness profiles for fast layout and gutter analysis.
  * Contrast-aware brightness scoring prioritizing rich artwork boundaries over empty white backgrounds or murky shadows.
  * Panel edge alignment rewards and displacement penalties ensuring clean placement along panel corners.
* **🤖 AI Upscaler Improvements:** Automatically bypasses short images (below minimum height threshold) during AI enhancement to prevent errors and wasted GPU/CPU cycles.
* **📂 Natural Sorting & Archive Handling:** Enhanced natural sorting order for extracted images from ZIP, CBZ, and PDF containers.
* **💻 PEP 8 & Full Codebase Documentation:** 100% comprehensive English docstrings, clean formatting, and PEP 8 compliance across `main.py` and `engine.py`.

---

# 🚀 PhotoSlicer v5.1: More Professional Than Ever

**Version 5.1 is here!** This major update brings a smart watermarking system with speech bubble detection, layered PSD export with editable watermark layers, and extensive UI/UX improvements.

### 🌟 What's New (v5.1)

* **🔍 Margin Edge Artifact Ignoring:** Smartly ignores side margin artifacts such as scrollbars, screenshot UI indicators, or edge borders during cut-point scanning to ensure clean panel gap detection.
* **🛡️ Robust Slice Capping & Stream Error Fix:** Automatically enforces slice height capping for all export formats (including JPEG's 65,500px dimension limit) with an even-cut fallback mode, completely eliminating `broken data stream` exceptions on ultra-tall images.
* **🖼️ Smart Watermarking System:** Added a layout-aware watermarking system that automatically detects panel borders and gutters.
* **💬 Speech Bubble Avoidance:** Watermarks are intelligently placed to never overlap with dialogue bubbles using advanced detection algorithms.
* **📐 Native PNG Resolution:** Uses original PNG resolution for crisp, high-quality watermark rendering.
* **📝 Advanced Filename Patterning:** Custom filename templates with a visual guide for organized output.
* **📂 Layered PSD Export:** PSD output with editable watermark layers for professional editing in Photoshop.
* **⚡ Watermark Speed Boost:** Significant performance improvements in watermark processing.
* **🎨 Theme Startup Flash Fix:** Prevent theme flash when launching the application.
* **🎞️ Animated Preset Names:** Preset names animate on hover when they overflow, improving readability.
* **🔧 Multiple Bug Fixes:** Fixed PSD black background issue, About Us tab loading bug, preset preservation issue, and more.

---

# 🚀 PhotoSlicer v5.0: A Design Revolution

**Version 5.0 is here!** A major UI overhaul focusing on true glassmorphism, drag-and-drop support, and fundamental improvements.

### 🌟 What's New (v5.0)

* **📂 Drag & Drop Support:** Drag and drop folders directly onto the app with an animated drop zone.
* **💎 Real Glassmorphism Tabs:** Tabs with real glass effect and a sliding glass pill indicator.
* **📊 Collapsible Progress Bar:** Workspace progress bar with auto-collapse animation.
* **🔔 Notification Toggle:** Toggle sound and notifications on/off.
* **🛡️ UI Freeze Fix:** Fixed interface freezing when errors occur during processing.
* **🔄 Single-Mode Pause Fix:** Fixed pause/resume functionality in single-folder mode.
* **📝 Progress Bar Label Fix:** Shows "Status" instead of "Current" in single-folder mode.
* **🔧 Format Dropdown Overlap Fix:** Fixed dropdown menu overlap issues.
* **✨ Icon Audit:** Comprehensive review and improvement of all application icons.

---

# 🚀 PhotoSlicer v4.5: Ultimate Customization

**Version 4.5 is here!** This release focuses on unparalleled customization with custom themes, advanced settings, and UX improvements.

### 🌟 What's New (v4.5)

* **🎨 Custom Theme Editor:** Create your own theme with a live color wheel, 10x10 grid, and saturation slider.
* **🌈 Adaptive Contrast:** Foreground colors automatically adjust based on theme brightness for readability.
* **⚙️ Settings Tab:** Dedicated settings panel with configurable save location.
* **🖼️ Improved Color Picker:** Live wheel preview, 10x10 grid, and dual-modal experience.
* **✨ Glassmorphism Modal UI:** Professional glass design with glows and refined buttons.
* **📊 Collapsible Progress Bar:** Optimized workspace with collapsible progress bar.
* **🔄 Dropdown Overlap Fix:** Fixed format dropdown menu overlap issues.
* **🔧 Enhanced About Us Tab:** Glassmorphism cards with feature highlights.
* **🌐 Complete Persian Translations:** Added missing translations for Version and Python labels.
* **📏 WebP Dimension Handling:** Support for WebP's 16383px dimension limit.
* **🔢 Sliding Glass Tabs:** Real glassmorphism tabs with sliding pill indicator.

---

# 🚀 PhotoSlicer v4.4: New Export Formats

**Version 4.4 is here!** This update adds CBZ format support, a preset system, and a revamped directory address section.

### 🌟 What's New (v4.4)

* **📚 CBZ Support:** Added CBZ (Comic Book Zip) output format for comic libraries.
* **🔄 Export UI Revamp:** Complete redesign of the export format selection UI.
* **💾 Preset System:** Save and load entire configurations for quick reuse.
* **⏹️ Full Stop Process:** Added option to fully stop the processing mid-operation.
* **📁 Directory Address Redesign:** Improved folder selection with new design layout.
* **🔧 WebP Bug Fix:** Fixed dimension limit handling for WebP format.

---

### 📥 Installation

Download the latest **ZIP** file from the [Releases page](https://github.com/esmail-mkh/PhotoSlicer-Go/releases/latest), extract it, and run `PhotoSlicer.exe`. Enjoy!
