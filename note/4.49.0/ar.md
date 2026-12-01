# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

صفحة الإصدار على GitHub (بالإنجليزية)، مع رابط التنزيل: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

<div dir="rtl">

IU0VYT Flash V.4.49.0 لنظام Microsoft Windows 10/11

### الجديد
- **Radtel RT-950 Pro مع البرنامج الثابت nicFW950 (الإصدارات 4 و5 و6)**: تستعمل البطاقة الآن بيانات هذا البرنامج الثابت (موضع القنوات، مستويات القدرة، العرض التلقائي، الاتصال) ولها جدول إعدادات خاص بها. في السابق لم تكن قنوات هذه الإصدارات تُقرأ بالشكل الصحيح. RT-880 مع nicFW880 لا يتغيّر.
- **Radtel RT-950 Pro مع البرنامج الثابت Ferrite**: بطاقة جديدة تجريبية لقراءة القنوات وكتابتها (حتى 4000). تُختار يدويًا.
- **Radtel RT-950 Pro، نسخة كاملة من الذاكرة (4 ميبيبايت)**: زر جديد في نافذة البرنامج الثابت، يُستعمل مع البرنامج الثابت «Backup & Restore» لمؤلف nicFW. يحفظ ملفًا بامتداد ‎.950spi. للقراءة فقط: الاستعادة غير متوفرة بعد.
- **البرامج الثابتة لمؤلف nicFW الخاصة بـ RT-950 Pro**: يتعرّف البرنامج على nicFW950 6.00.19d و«Backup & Restore» و«recovery» وبرامج الاختبار الثابتة ويعرض وصفها.
- **Retevis، 4 طرازات جديدة مستمَدة من برامج الشركة المصنّعة**: H777D بنسختَي FRS وPMR (16 قناة بأسماء)، RT22MAX (14 قناة و7 إعدادات وكلمة مرور البرمجة ضمن الإعدادات)، RT7 (16 قناة و15 إعدادًا).
- **الضغط يدويًا على «التعرّف» وبطاقة الجهاز مفتوحة مسبقًا**: لم يعد البرنامج يعيد قراءة الذاكرة كلها: يجري فحصًا قصيرًا وينبّه إلى أن الجهاز معروف مسبقًا (شوهد وجُرّب على Bajeton BJ-9000). زر جديد «نسيان الأجهزة التي سبق التعرّف عليها».
- **التعرّف التلقائي**: عندما يجيب جهاز ويبحث البرنامج عن الطراز يظهر التنبيه «تم اكتشاف جهاز: جارٍ البحث عن الطراز. يُرجى الانتظار.».
- المعرض: 710 طرازات من 54 علامة (660 بالقنوات، 606 بالإعدادات).

### ملاحظات
- جديد RT-950 Pro (nicFW950 وFerrite والنسخة الكاملة) لم يُجرَّب على جهاز حقيقي: ابدأ بالقراءة فقط. البرنامج الثابت «Backup & Restore» يُستعمل على RT-950 Pro فقط.
- لم يُجرَّب أيّ من طرازات Retevis الأربعة على جهاز حقيقي: ابدأ بالقراءة فقط. H777D وRT22MAX يُختاران يدويًا («التعرّف» لا يميّزهما).
- برنامج مستقل، غير تابع للشركات المصنعة للأجهزة.
- اجتياز مجموعة الاختبارات كاملة: الجزء العام؛ و915 مقارنة للبنية و380 قراءة / كتابة مطابقة لـ CHIRP.

</div>
