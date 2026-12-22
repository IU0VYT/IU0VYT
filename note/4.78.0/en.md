# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub><b>English</b></sub></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Release page on GitHub, with the download: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 for Microsoft Windows 10/11

### What's new
- **Radtel RT-950 Pro with BARA, language texts after the firmware**: fixed the error “the BARA firmware in the radio does not use the language file” that appeared when the texts started by themselves right after the firmware was loaded (for example going from Ferrite to BARA): any error line from the radio that had just restarted was taken for a firmware that was too old; the program now waits, retries and writes in the log what the radio answered
- **Radtel RT-950 Pro, origin of the full copy**: the program remembers which firmware was in the radio when each full copy was made (the tab it was made from; for a copy pointed to by hand it asks) and warns, before using or restoring it, if it is not the one made with the original Radtel firmware
- **Kenwood TM-G707 and TM-V7**: new tabs for the two mobile radios (channels read and written one at a time with the radio switched on; the TM-V7 has one tab per band), with the repeater offset written to the radio
- Gallery: 831 models of 64 brands (781 with channels, 701 with settings).

### Notes
- The fix for the BARA texts and the two Kenwood radios are tested with simulated radios, not yet on real radios.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: general part and firmware tests; comparisons with CHIRP not repeated (drivers unchanged).

---

This version also includes the news of versions 4.71.0 to 4.77.0, which did not have a stable release of their own. Here they are, from the most recent.

## IU0VYT Flash 4.77.0

### What's new
- **Radtel RT-950 Pro with BARA, language choice**: fixed the “404 Not Found” error of the “Choose the language…” button (the language list was requested from the author's page with the wrong file name); the box now says that choosing a language downloads and installs both its firmware and its texts by itself, and the manual route with the two files already downloaded remains
- **Radtel RT-950 Pro, full memory copy**: the firmware change procedures now say that the copy you need is the one made with the original Radtel firmware: from the original tab you make it before changing firmware, from the tabs of the other firmware (nicFW950, Ferrite, Hiram, BARA) you point to that one, without being asked for a new one
- **Bajeton BJ-8300, firmware window**: it now says that the firmware can be updated, replaced completely with the non-original TEMPRA firmware and brought back to the original, with the links to download both firmware files
- **Icom ID-31A, ID-51, ID-51 Plus and ID-51 Plus2**: the D-STAR callsign lists (MYCALL, URCALL, repeaters) among the settings, read-only as in CHIRP

### Notes
- The BARA language choice was tested against the author's real page (BARA 2.2.9, Italian: list, download and checksum check) and with a simulated radio, not yet on a real radio. The D-STAR lists are compared with CHIRP.

## IU0VYT Flash 4.76.0

### What's new
- **Radtel RT-950 Pro with BARA, language choice**: in the firmware window the new «BARA language» box lists the languages published by the author, downloads from the author's page the firmware of the chosen language and its text file, checks them against the author's SHA-256 checksums and, after the update, has the radio write the language texts; an .ext.bin file already downloaded can be used too
- **RT-950 Pro firmware**: the «Where to download the firmware» links of every card (original, nicFW950, Ferrite, Hiram, BARA) now include the BARA page
- **Settings**: added for Kenwood TH-D74, TH-D75 and TM-D750 and for Radioddity DB40-G

### Notes
- The BARA language choice is verified with a simulated radio and with the author's real files (BARA 2.2.7, English and Italian), not yet on a real radio. The program neither contains nor redistributes BARA files: it downloads them, at your choice, from the author's page. The new settings are compared with CHIRP.

## IU0VYT Flash 4.75.0

### What's new
- **Radtel RT-950 Pro with the BARA firmware**: new tab «RT-950 Pro (firmware BARA)»: channels 1 to 960, settings (including zone names), automatic recognition with «Identify» and firmware; BARA is updated with its .btf file and swapped with the original firmware, nicFW950, Ferrite and Hiram under the same rules as the other tabs; from a radio running BARA the program takes it into the bootloader by itself
- **Repeater archive**: the side editing panel is closed with the new «✕ Close the panel» button, always visible at the bottom of the panel, or with the Esc key; it opens again with a click on a repeater in the list

### Notes
- The BARA tab is verified with a simulated radio and with the real firmware files (BARA 2.2.7), not yet on a real radio: start with reading only. BARA's texts for languages other than English are still loaded with the author's BARA App program.

## IU0VYT Flash 4.74.0

### What's new
- **Bajeton BJ-8300, firmware**: fixed the update that did not start in 4.73.0 («the radio did not show up in update mode»): with the radio set to update mode by hand (switched on while holding down both side PTT keys) the program now sends it the start command, as the manufacturer's program does; this applies to updating, installing TEMPRA and going back to the original firmware

### Notes
- The fix is verified on a simulated radio and with the two real firmware files (original V0.12 and TEMPRA V4.6T), not yet on the real radio.

## IU0VYT Flash 4.73.0

### What's new
- **Bajeton BJ-8300 with TEMPRA, «Identify»**: a radio with the TEMPRA firmware is now recognised automatically, at every cable speed (460800, 115200, 57600 baud), and its tab opens; with the original-firmware tab a TEMPRA radio is no longer read by mistake: the program points to the right tab
- **Bajeton BJ-8300, firmware**: the radio enters update mode only by hand (switched on while holding down both side PTT keys): the window now guides only this procedure, for updating, installing TEMPRA and going back to the original firmware
- **TEMPRA**: the settings now include the APRS callsign, recipient and last message, the last Morse message, the C channel and VFO C
- **Quansheng UV-K1 / UV-K5 V3 with the deltafw firmware**: new tab: channels, basic settings, automatic recognition and loading of the deltafw .bin file; going back to the original or to another firmware works as in the other tabs
- **Repeater archive**: the «Locator» column stays visible but is no longer edited in the row: the locator is corrected in the side panel of the repeater

### Notes
- The new features are verified on simulated radios (TEMPRA also with its author's module for CHIRP, deltafw against the firmware sources), not yet on real radios: read only first.

## IU0VYT Flash 4.72.0

### What's new
- **Repeater archive**: new «Locator» column in the archive table and in the «Import repeaters into the archive» window; the locator can be corrected by hand with a double click, also before importing
- **Bajeton BJ-8300 with the TEMPRA firmware**: new tab for tempraturbo's non-original firmware (V3.8T to V4.6T): channels, 16 banks («Banks» column: a channel can be in more than one bank), bank names and settings; TEMPRA update and return to the original firmware with the .anc files
- **A tab for each non-original firmware**: Quansheng UV-K5 / UV-K6 / UV-5R Plus with F4HWN, with egzumer and with IJV V3, UV-K1 / UV-K5 V3 with F4HWN Fusion and with IJV V4, V5, V6, TIDRADIO TD-H8 with nicsure's modification: each tab handles the channels, settings and firmware of its own firmware
- **Kenwood TM-D710 and TM-D710G in «clone mode»**: radio settings (66 items)

### Notes
- The TEMPRA tab is verified on a simulated radio and against its author's module for CHIRP (same bytes over the cable), not yet on a real radio: read only first.

## IU0VYT Flash 4.71.0

### What's new
- **Radtel RT-950 Pro with Ferrite and with Hiram, “Local zone”**: new “Locator” column in the channel table: the repeater position (locator, or latitude and longitude) is read and written over the cable, and it is what the radio uses to build the zone of the nearby repeaters; repeaters forwarded from the Repeater archive carry the locator of the list (for example the “QRA (L)oc” column of the IK2ANE list)
- **Ferrite and Hiram settings**: new “Fixed position” entry (locator or coordinates), used by the radio when there is no GPS fix; the “Local zone” entry (Off, 10, 20, 30, 50, 80 km) now carries this name
- **OpenGD77**: the same “Locator” column for the repeater position that the firmware keeps in every channel

### Notes
- The channel position is verified on simulated radios and has not yet been tried on a real radio: read only first.
