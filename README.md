<div dir="rtl" align="right">

# 💎 زمرد آوا برای Rebecca

**Zomorod-Rebecca** — قالب مستقل صفحه اشتراک ربکا، با رابط کاربری زمرد آوا و چهار تم قابل شخصی‌سازی.

[English](README.en.md) · [نسخه‌های منتشرشده](https://github.com/soheil819/zomorod-rebecca-ava/releases)

## نصب تک‌خطی

روی سرور پنل Rebecca (نه نود)، این دستور را اجرا کنید. به Bash، Python 3 و curl نیاز دارید. در پایان، URL پنل و کلید API ادمین Full Access را وارد کنید؛ کلید در ترمینال پنهان است و ذخیره نمی‌شود.

</div>

```bash
tmp=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v0.1.2-preview/install.sh" -o "$tmp" && sudo bash "$tmp"
```

<div dir="rtl" align="right">

> پیش‌نمایش 0.1.2: قبل از استفاده عمومی، روی ساب آزمایشی بررسی کنید. نصب‌کننده ابتدا فایل‌ها را با SHA-256 بررسی می‌کند، تنظیم قبلی را ذخیره می‌کند و تنها فیلدهای صفحه اشتراک را از API رسمی Rebecca تغییر می‌دهد. **سرویس‌ها ریستارت نمی‌شوند** و قالب‌های Clash، Sing-box، Xray، تنظیمات نود یا کاربران تغییر نمی‌کنند. تنظیمات اختصاصی ادمین‌ها حفظ می‌شوند.

### نصب فقط فایل‌ها (بدون تغییر پنل)

</div>

```bash
tmp=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v0.1.2-preview/install.sh" -o "$tmp" && sudo bash "$tmp" --files-only
```

<div dir="rtl" align="right">

در Settings → Subscriptions، از پوشه سفارشی موجود استفاده کنید، Use default را فقط برای Subscription Page Template خاموش کنید و مسیر نسبی زیر را انتخاب کنید. اگر پوشه سفارشی تنظیم نشده، از مسیر نمایش‌داده‌شده در نصب‌کننده استفاده کنید.

</div>

```text
subscription/zomorod-rebecca-0.1.1-preview.html
```

<div dir="rtl" align="right">

اگر Rebecca داخل Docker است، باید مسیر داده در کانتینر قابل خواندن باشد. گزینه‌های `--data-dir`، `--templates-dir` و `--panel-templates-dir` برای مسیرهای متفاوت میزبان/کانتینر هستند؛ نصب‌کننده پوشه سفارشی دیگری را خودکار جایگزین نمی‌کند. برای API راه دور HTTPS و گواهی معتبر لازم است.

## امکانات
- چهار تم Original، Neon، Atlas و Glass، شش پالت و انتخاب رنگ دلخواه.
- حالت روشن/تاریک و چهار زبان فارسی، English، Русский و 中文.
- مصرف، تاریخ انقضا، تاریخچه ۲۴ ساعت تا ۹۰ روز، تفکیک نود و تعداد نقاط اتصال فعال در صورت گزارش سرور.
- لینک ساب، QR، جست‌وجو، فیلتر و کپی کانفیگ‌ها.
- دانلود بومی OpenVPN، WireGuard و AmneziaWG؛ اطلاعات اختصاصی SSTP، L2TP/IPsec، PPTP، IKEv2، Cisco AnyConnect و GRE.
- اعلان متنی، برنامه‌های پیشنهادی و استودیوی آفلاین انتخاب تم و امکانات؛ بدون وابستگی به API پاسارگارد.
- فایل‌های HTML مستقل. هیچ تغییری در خروجی کلاینت‌ها ایجاد نمی‌شود.

## تنظیمات ظاهر داخل خود Rebecca (جدید در 0.1.2)

برای نسخه‌هایی که افزونه Native را دارند، در System → Settings → Subscriptions کادر «تنظیمات ظاهری زمرد» نمایش داده می‌شود. تم، پالت، رنگ دلخواه، زبان، نام برند، راه پشتیبانی، نمایش بخش‌ها، زمان‌بندی اعلان و فهرست اپ‌ها به‌صورت مستقیم و بدون ریستارت ذخیره می‌شوند. تنظیمات فعال v0.1.1 در ارتقا حفظ می‌شوند.

**این قابلیت صرفاً با جایگزینی فایل HTML در یک ربکای استاندارد اضافه نمی‌شود.** افزونهٔ مستقل [native-settings](native-settings/README.md) را روی سورس مجاز خود Rebecca نصب و با روش رسمی همان پروژه Build/Deploy کنید. هیچ سورس یا باینری خصوصی Rebecca همراه انتشار نیست. نصب معمولی قالب همچنان بدون تغییر باینری کار می‌کند؛ برای پنل‌های بدون افزونه، Studio جدا در دسترس است.

## استودیوی تنظیمات
فایل [studio.html](https://github.com/soheil819/zomorod-rebecca-ava/releases) را دانلود و در مرورگر باز کنید. چهار تم، رنگ‌ها، نام برند، پشتیبانی، زبان، نمایش بخش‌ها، ساعت‌بندی اعلان و فهرست اپلیکیشن‌ها را تنظیم کنید و از دکمه دانلود قالب استفاده کنید. خروجی HTML را در پوشه سفارشی Rebecca با نام جدید ذخیره و در تنظیمات Subscription Page Template انتخاب کنید.

| Original | Neon |
|---|---|
| ![Original](screenshots/original-desktop.png) | ![Neon](screenshots/neon-desktop.png) |
| **Atlas** | **Glass** |
| ![Atlas](screenshots/atlas-desktop.png) | ![Glass](screenshots/glass-desktop.png) |

![استودیو تنظیمات](screenshots/studio.png)

## بازگشت به نسخه قبلی
نصب‌کننده مسیر نسخه پشتیبان JSON را به شما نشان می‌دهد. برای بازگرداندن فقط همان سه فیلد تنظیمات (بدون بازنویسی قالب‌های دیگر)، دستور زیر را اجرا کنید و مسیر واقعی backup را جایگزین کنید. اگر تنظیمات بعداً تغییر کرده باشد، نصب‌کننده از بازنویسی آن امتناع می‌کند.

</div>

```bash
tmp=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v0.1.2-preview/install.sh" -o "$tmp" && sudo bash "$tmp" --rollback /path/to/settings-backup.json
```

<div dir="rtl" align="right">

## وضعیت تست
رندر موتور واقعی Rebecca/Pongo2، Build، هشت ترکیب دسکتاپ/موبایل، API خواندنی ساب تست، استودیوی خروجی و ۷ آزمون نصب/بازگشت تأیید شده‌اند. آزمایش اتصال واقعی همه پروتکل‌ها و Push بومی تکمیل نشده است؛ جایگاه پینگ مرورگر مقدار ساختگی نمایش نمی‌دهد. این نسخه Preview است.

## اعتبار و سورس
این پروژه پورت مستقل [Zomorod-Ava](https://github.com/soheil819/zomorod-pasarguard-ava) بر پایه طرح اصلی [Zomorod by PEDIHS](https://github.com/PEDIHS/zomorod-template) است؛ اعتبار طراحی و کد اصلی متعلق به نویسندگان آن است. این پروژه وابسته یا ریلیز رسمی Rebecca نیست و هیچ سورس خصوصی، توکن یا تنظیم واقعی سرور در آن منتشر نشده است.

</div>
