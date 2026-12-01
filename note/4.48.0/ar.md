# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub><b>العربية</b></sub></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

صفحة الإصدار على GitHub (بالإنجليزية)، مع رابط التنزيل: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

<div dir="rtl">

IU0VYT Flash V.4.48.0 لنظام Microsoft Windows 10/11

### الجديد
- **الكتابة بعد النسخة الاحتياطية**: مع خيار «قراءة الجهاز أولًا وحفظ نسخة احتياطية» كانت الكتابة قد تنتهي فوراً برسالة «الجهاز لا يستجيب». بعض الأجهزة تعيد التشغيل بعد كل اتصال، حتى بعد القراءة فقط (لوحظ ذلك في Baofeng UV-5R III و UV-5R5، وأبلغ عنه مستخدمان). الآن ينتظر البرنامج ويعيد المحاولة إلى أن يصبح الجهاز جاهزاً (حتى 45 ثانية). يسري التصحيح على جميع الأجهزة.
- **لغات الواجهة**: أُزيلت الإيطالية التي كانت تبقى في اللغات الاثنتي عشرة الأخرى في رسائل الخطأ وعناوين نوافذ القراءة والكتابة وسطر التقدم («جارٍ القراءة… 90%»).
- **Retevis، ثمانية طرازات جديدة مستمدة من برامج الشركة المصنعة**: RT17 و RT617 و RT67 و RT667 و RB635 و RT618 (القنوات والإعدادات)؛ B3S و B63S (القنوات و9 إعدادات).
- **كلمة مرور البرمجة**: لم تعد توقف القراءة ولا الكتابة في Radtel RT-13 و RT-830 و RT-850 و RT-69 GPS و RT-4D و RT-6D و RT-1000 Pro و Bajeton DM-5000 وعائلة Baofeng BF-T17 / BF-T18 / GT-18؛ وتبقى كلمة المرور كما هي.
- **Baofeng UV-5R5**: أصبح في قائمة الطرازات، ضمن بطاقة UV-5R.
- المعرض: 705 طرازات من 54 علامة (655 بالقنوات، 604 بالإعدادات).

### ملاحظات
- تصحيح الكتابة بعد النسخة الاحتياطية جُرِّب على أجهزة محاكاة، ولم يُجرَّب بعد على جهاز حقيقي.
- لم يُجرَّب أي من طرازات Retevis الثمانية على جهاز حقيقي: ابدأ بالقراءة فقط. B3S و B63S يجيبان مثل Baofeng UV-5R: يجب اختيار البطاقة يدوياً.
- برنامج مستقل، غير تابع للشركات المصنعة للأجهزة.
- اجتياز مجموعة الاختبارات كاملة: الجزء العام؛ و915 مقارنة للبنية و380 قراءة / كتابة مطابقة لـ CHIRP.

</div>
