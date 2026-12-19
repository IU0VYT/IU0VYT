# IU0VYT Flash 4.67.0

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

Release page on GitHub, with the download: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 for Microsoft Windows 10/11

### What's new
- **Ferrite and Hiram: SSB module from Radtel's real files**: fixed “Install the SSB module…”, which answered “the SSB module is not in this file” with every original .BTF file (V0.27, V0.29, V0.30): Radtel's files end with a short block and the program discarded them before searching. The module is now found; a file that is not for the RT-950 Pro has its own message. Same fix when going back to the original firmware from Ferrite and from Hiram
- Gallery: 816 models of 64 brands (766 with channels, 680 with settings).

### Notes
- Successfully tested on a real RT-950 Pro: with Hiram, installing the SSB module, the zones and going back to the original firmware V0.30; with Ferrite, installing the SSB module.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1225 structure comparisons and 507 reads / writes identical to CHIRP.

---

This version also includes the news of versions 4.47.0 to 4.66.0, which did not have a stable release of their own. Here they are, from the most recent.

## IU0VYT Flash 4.66.0

### What's new
- **Ferrite and Hiram: zones**: “Zone” column in the channel table, “Zone names” window that adds, renames and removes zones, “Assign to zone…” button for several channels at once; zones are read and written with the channels. Fixes the channel written by the program that did not appear on the radio's display until it was given a zone (tested on the RT-950 Pro with Hiram)
- **Ferrite and Hiram: SSB module**: “Install the SSB module…” button in the firmware window: the program takes it from your own original Radtel .BTF file and hands it to the powered-on radio, which checks and keeps it; without the module the radio receives only AM and FM
- **RT-950 Pro firmware window**: with Hiram, buttons, warnings and the confirmation word name Hiram instead of Ferrite; new button to save the full memory copy to another folder too

### Notes
- Zones and the SSB module have not yet been tested on a real radio: read the radio first and keep the copy.

## IU0VYT Flash 4.65.0

### What's new
- **Radtel RT-950 Pro with the Hiram firmware**: new tab “RT-950 Pro (Hiram firmware)”, recognised automatically, with channels, settings and firmware management (update, reload, replace). The radio's four firmwares (Radtel original, nicFW950, Ferrite, Hiram) can be swapped with one another in every direction with the same guided procedure; from the tab of another firmware the radio is neither read nor written
- **Ferrite and Hiram: more settings**: 45 new items, divided into groups: callsign, owner card, screen, scanning, position and GPS, APRS, DTMF, HF receiver

### Notes
- Hiram has not been tried on a real radio: read only first; to change firmware, make the full copy of the memory first and follow the guided procedure.

## IU0VYT Flash 4.64.0

### What's new
- **Three new radios with the CHIRP drivers**: Yaesu FT-8000R dual-band mobile (50 + 50 channels), Retevis MA1 dual-band mobile (999 channels) and Retevis RT97S GMRS repeater (16 channels), with channels and settings
- **Update check**: the “Check for updates at every start” box in the “Info” tab is now remembered after the program is closed; before, the choice was lost at every restart
- **Privacy**: the e-mail address of a CHIRP author was removed from a code comment (the name stays)

### Notes
- New radios verified on simulated radios and compared byte by byte with CHIRP; none has been tried on a real radio: read only first.

## IU0VYT Flash 4.63.0

### What's new
- **RT-950 Pro, new “Reload” choice**: in the firmware window, next to “Update” and “Replace”, “Reload” puts the tab's firmware back (original, nicFW950 or Ferrite), even in the same version: it is the way out of the “Backup & Restore” service firmware loaded by mistake, or the remedy after a failed load
- **Simpler firmware windows**: shorter explanations and captions, technical notes and repeated sentences removed, collapsible boxes for the service firmware and the download links
- **Hiram and firmware derived from Ferrite**: besides the channels, the settings shared with Ferrite are handled; the unsigned .ffw file (hiram-tx.ffw) can be loaded from the Ferrite tab, with a warning and the same checks on hashes and memory areas
- **Quansheng UV-K5 with the series 5 bootloader**: firmware update with the encrypted transfer, following the protocol published by the free program K5TOOL (GNU GPL v3)
- **Privacy**: note in the “Info” tab and PRIVACY.md file: the program collects no data; the update check at start-up can be turned off; the names of people who reported bugs were removed from code comments

### Notes
- New features verified on simulated radios. The real Hiram file was checked by the program, but Hiram and the series 5 bootloader have not been tried on a real radio: read only first.
- No firmware is included in the package: the files are downloaded from their authors' pages and remain under their licenses.

## IU0VYT Flash 4.62.0

### What's new
- **RT-950 Pro, all firmwares in the stable version too**: full memory copy and restore, switching between the original firmware, nicFW950 and Ferrite, and writing the parts of the .ffw file are no longer test functions: the author tried them on a real RT-950 Pro on 15 December 2026 and they all succeeded at the first attempt
- **RT-950 Pro firmware window**: explanation next to the Ferrite parts button (it is enabled after choosing the .ffw file), warning about the «Backup & Restore» service firmware (do not load it unless needed, and how to recover), updated .ffw file warnings
- **Firmwares derived from Ferrite (for example Hiram)**: the radio is recognised as an «unofficial build» and only the channels are handled; settings are neither read nor written, because they may be in different positions. A .ffw file not signed by the author of Ferrite is not loaded
- **Backup copies**: new «Export a backup copy…» button in the cable window: it saves a duplicate of a copy wherever you want, read back and compared; the original stays in its folder
- **Translations and licenses**: all the texts of the RT-950 Pro firmware window are now translated into the 12 languages; AUTHORS_AND_LICENSES states precisely what comes from the nicFW950, Ferrite, Hiram and K5TOOL projects (technical facts only, no code) and that Ferrite is under the PolyForm Noncommercial license. Quansheng: a radio with a series 5 bootloader is recognised and the program stops with a clear message

### Notes
- The RT-950 Pro functions were tried by the author on a real radio (original firmware V0.30, nicFW950, Ferrite 0.9.12) with 4.61.0. What is new in this version (firmwares derived from Ferrite, export of the copies, series 5 bootloader) is verified on simulated radios: Hiram has not been tried on a real radio.
- No firmware is included in the package: the files are downloaded from their authors' pages and remain under their licenses.

## IU0VYT Flash 4.61.0

### What's new
- **RT-950 Pro, restore of the full memory copy**: it succeeds at the first attempt. The final check of the blocks is now done right after writing: before, it came after a wait during which the service firmware went back to its starting speed, and the radio seemed not to answer (test-version function)
- **RT-950 Pro with Ferrite**: “Identify” and automatic identification recognise the radio; before, the tab had to be chosen by hand and the notice “a device answers but cannot be read” appeared
- **“Identify” with the tab already open**: for the RT-950 Pro with nicFW950 or Ferrite and for radios with nicFW a short check is enough, without reading the whole memory again
- **RT-950 Pro firmware window**: box about the “Backup & Restore” service firmware (when it is needed, how to use it, button to download it), links to the pages where the latest original firmware, nicFW950, Ferrite and service firmware can be downloaded, “Copy the log” button; a restore is valid for one firmware change only

### Notes
- Restoring the full copy and the steps involving Ferrite remain test functions. The author tried them on a real RT-950 Pro with 4.60.0; the fixes in this version are verified on simulated radios that behave like the real one.
- The new texts of the firmware window are in Italian and English.

## IU0VYT Flash 4.60.0

### What's new
- **Radtel RT-950 Pro with Ferrite 0.9.12**: fixed the “unknown radio version” error that appeared on every connection from the Ferrite card (channels, settings, parts of the .ffw file)
- **RT-950 Pro, restore of the full memory copy**: it no longer ends with an error at the first attempt. The service firmware does not confirm the final save: the program now reads back and checks every written block and completes by itself (test-version feature)
- **RT-950 Pro, firmware switches in test versions**: stock firmware, nicFW950 and Ferrite in every direction, with a step-by-step guided procedure, small “i” buttons that open a short explanation, and a full memory copy checked by the program before any switch involving Ferrite. Stable versions keep the switch between stock and nicFW950

### Notes
- The switches involving Ferrite and the restore of the full copy are test features: they appear only in test versions and are verified on simulated radios; tests on the real radio are in progress.
- The new texts of the test features are in Italian and English.

## IU0VYT Flash 4.59.0

### What's new
- **Radtel RT-950 Pro, guided firmware replacement**: in the firmware window, «Replace» now guides you step by step between the original firmware and nicFW950: what to do before loading (save channels and settings, full memory copy recommended, original .BTF file at hand) and what to do afterwards; the load starts only when every line is ticked. Moving to Ferrite stays in the test versions only; from the Ferrite tab the firmware can only be updated, and to go back the program points to the author's Ferrite Console
- **Alternative Lists from 5 to 10**: in the repeater archive the addresses other than IK2ANE's that can be saved go from 5 to 10, in the «Alternative Lists» window and in the address drop-down menu; those already saved stay where they are
- **Yaesu FT-70DR / FT-70DE aligned with the December 2026 CHIRP**: C4FM digital channels, cross tones (DCS on transmit only, tone / DCS, DCS / tone), channel name rewritten only when it changes, banks handled as the radio does and 13 more settings (51 in all)

### Notes
- The guided firmware replacement of the RT-950 Pro follows the indications of the firmware authors, but has not been tried on a real radio.
- Yaesu FT-70D: verified by comparison with CHIRP and with a simulated radio, not on a real radio: read only first.

## IU0VYT Flash 4.58.0

### What's new
- **Alternative lists in the repeater archive**: in «Import repeaters into the archive» you can save up to 5 addresses other than IK2ANE's, each with an optional label (30 characters) and a numbered position; an address is saved only if it works and a taken position is overwritten only after confirmation. Saved addresses appear in the drop-down menu and in the window of the new «Alternative Lists» button
- **Radtel RT-950 Pro, one firmware per card**: each of the three cards (original firmware, nicFW950, Ferrite) has its own «Update the firmware»: you update the card's firmware or replace it with one of the other two, and the program checks that the chosen file is the right one
- **Five handhelds and one mobile with CHIRP drivers**: Boristone BR-3, Weierwei VEV-V8 Plus and VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) and the BridgeCom BCM-220 mobile; settings for the BR-3, KG-UV96G and BCM-220
- **Aligned with the December 2026 CHIRP**: Kenwood TM-D750 (channel band written the way the radio expects), Wouxun KG-WV50 (channel positions) and the KG-UV8D family (deleted channels as in factory radios)

### Notes
- None of the new radios has been tried on real hardware: read only first.
- Yaesu FT-70D: not yet aligned with the December changes to the CHIRP driver; it behaves as in version 4.57.

## IU0VYT Flash 4.57.0

### What's new
- **Five mobile radios with the CHIRP drivers**: AnyTone AT-5888UV III (750 channels), Retevis RA87 (GMRS, two sides of 100 channels), BTECH UV-50X3 (two sides of 500 channels), Yaesu FTM-300DR and FTM-150E (999 channels, the copy is started from the radio)
- **Settings for all five**: with CHIRP's items; the delicate items (band limits, radio stun / kill, power-on password) are left out

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.56.0

### What's new
- **Eight mobile radios with the CHIRP drivers**: Luiton LT-725UV, Baojie BJ-218 (also Zastone and Hesenate) and BJ-318 (128 channels per band), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus and KG-UV920P-A (999 channels), Retevis RT98 (199 channels, also in the PMR446 and Freenet versions)
- **Settings for seven of these radios**: all except the Baojie BJ-318, with CHIRP's items; the delicate items (band limits, radio stun / kill, factory data) are left out

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.55.0

### What's new
- **Eight mobile radios with the CHIRP drivers**: TYT TH-7800 and TH-9800 (800 channels), Kenwood TM-D750 (1000 channels, D-STAR too), Yaesu FTM-350 (501 channels per side), Alinco DR-735T / DR-735E (1000 channels), Retevis RA86 (GMRS, 99 channels), Baojie BJ-9900 (128 channels per side) and Zastone ZT-D9000 (512 channels)
- **Settings for ten more radios**: TYT TH-7800 and TH-9800, Retevis RA86 and RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 and FTM-350 (APRS callsign), with the CHIRP entries

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.54.0

### What's new
- **Yaesu mobile radios with the CHIRP drivers**: FT-2800M (200 channels), FT-2900 / FT-1900 (200 channels; a single card for the R, E and extended-transmit versions: the program remembers the version declared by the radio when reading and uses it when writing), FT-8100R (99 VHF and 99 UHF channels), FT-90R (180 channels), FTM-3200D and FTM-7250D (199 channels, analog part); the clone is started from the radio
- **Icom IC-2730A / IC-2730E and Wouxun KG-WV50 with the CHIRP drivers**: channels of the Icom dual-band mobile radio and of the Wouxun handheld (names of up to 12 characters, also in Chinese)
- **Fix**: with the F4HWN Fusion 5.x firmware (Quansheng UV-K1 and UV-K5 V3) moving a channel no longer causes a program error (defect present since 4.15)

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.53.0

### What's new
- **Icom mobile radios with the CHIRP drivers**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 and ID-5100: channels, plus the settings of the IC-2300H and the D-STAR call sign lists of the IC-2200H, IC-2820H and ID-800H; all three memory sizes of the ID-5100 (they depend on the firmware) can be read
- **Yaesu mobile radios with the CHIRP drivers**: FT-1802M (200 channels) and FT-1500M (130 channels); the clone is started from the radio
- **Automatic identification**: if the cable port cannot be opened (missing cable driver, port in use by another program) the search no longer restarts continuously: the status says that the port cannot be opened, the diagnostic log no longer fills up and the search resumes by itself when the port becomes available again

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.52.0

### What's new
- **Mobile radios with the CHIRP drivers**: AnyTone AT-5888UV (also Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E and Jetstream JT270M / JT270MH (also two banks of 99 channels), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 and TK-860 / TK-862 / TK-868, Yaesu FT-8800 (dual band, 1024 channels), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: GMRS mobile not in CHIRP: channels and names taken from the manufacturer's software
- **Programming password from the cable window**: for Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo and Baofeng DR-1801UV: the user types it and the program sends it to the radio as the manufacturer's software does; on the TD-M11 it can also be seen, changed and removed among the settings
- **Fix**: moving a channel on the TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 and Explorer QRZ-1 no longer causes a program error (a defect present since version 4.2)

### Notes
- None of the new radios has been tried on real hardware: read only first.

## IU0VYT Flash 4.51.0

### What's new
- **Kenwood mobiles**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (channels and 24 settings) and TK-7102, TK-8102, TK-7108, TK-8108 (channels and 8 settings), with the CHIRP drivers
- **Radtel RT-950 Pro with Ferrite**: 34 settings read and written (the radio checks them); the .ffw update file opens from the firmware window, with the author's signature and the checksums verified
- **Programming password**: on the Baofeng DM-32UV it no longer stops reading or writing; on the Radioddity GM-30 family the program tries to go on and stops only if the radio itself does not proceed
- **In test versions only**: for the RT-950 Pro, restore of the full memory copy and writing of the Ferrite parts: experimental functions, not yet tried on a real radio

### Notes
- None of the new radios and functions has been tried on real hardware: read only first.
- The .ffw file has not yet been opened with a real file from the author of Ferrite; the experimental RT-950 Pro functions have their texts translated into English only.

## IU0VYT Flash 4.50.0

### What's new
- **"Identify" with a port that does not open**: the search now stops at once and says why. Before, it ran through all the attempts in an instant and ended with "No radio recognised after 175 attempts (0 s)" (cable on a USB hub, reported by a user). "Stop" now also stops a search that is waiting for the port: before, it answered that writing cannot be interrupted.
- **Texts left in Italian in the other languages**: fixed the message "No radio recognised…", which in English and in the other languages stayed half in Italian (reported by a user).
- **Baofeng UV-5R5**: it is now among the models of the "UV-5RX (5RX)" tab, with which a user read and wrote it.
- **Mobile radios, 33 new models with the CHIRP drivers (channels and settings)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 and GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 and KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (also the VOX versions), Midland DBR2500 and Yedro YC-M04VUS.
- **Kenwood, 6 new mobile radios**: TM-271, TM-281, TM-471, TM-V71, TM-D710 and TM-D710G, programmed one channel at a time through the PC port (channels only).

### Notes
- None of the new models has been tested on a real radio: read only at first. Radios that identify themselves as another model of the same family are chosen by hand.
- Kenwood TM-V71 / TM-D710: reading the 1000 channels takes a few minutes.

## IU0VYT Flash 4.49.0

### What's new
- **Radtel RT-950 Pro with the nicFW950 firmware (versions 4, 5 and 6)**: the tab now uses the data of this firmware (position of the channels, power levels, automatic bandwidth, connection) and has its own settings table. Before, the channels of these versions were not read correctly. The RT-880 with nicFW880 does not change.
- **Radtel RT-950 Pro with the Ferrite firmware**: new, experimental tab to read and write the channels (up to 4000). It is chosen by hand.
- **Radtel RT-950 Pro, full copy of the memory (4 MiB)**: new button in the firmware window, to be used with the «Backup & Restore» firmware by the author of nicFW. It saves a .950spi file. Read only: there is no restore yet.
- **Firmware by the author of nicFW for the RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» and the test firmware are recognised and described.
- **Retevis, 4 new models derived from the manufacturer's programs**: H777D in the FRS and PMR versions (16 channels with names), RT22MAX (14 channels, 7 settings and the programming password among the settings), RT7 (16 channels and 15 settings).
- **«Identify» pressed by hand with the radio's tab already open**: it no longer reads the whole memory again; it makes a short check and tells you the radio is already identified (seen and tested on the Bajeton BJ-9000). New button «Forget the radios already recognised».
- **Automatic identification**: when a radio has answered and the program is looking for the model, the notice «Radio detected: searching for the model. Please wait.» appears.

### Notes
- The news for the RT-950 Pro (nicFW950, Ferrite, full copy) has not been tested on real hardware: read only first. The «Backup & Restore» firmware must be used only on the RT-950 Pro.
- None of the 4 Retevis models has been tested on real hardware: read only first. The H777D and the RT22MAX must be chosen by hand («Identify» cannot tell them apart).

## IU0VYT Flash 4.48.0

### What's new
- **Writing after the backup**: with «first read the radio and save a backup» the write could end at once with «the radio does not respond». Some radios restart after every connection, even after a read only (seen on the Baofeng UV-5R III and UV-5R5, reported by two users). The program now waits and tries again until the radio is ready (up to 45 seconds). The fix applies to all radios.
- **Interface languages**: removed the Italian that was left in the other 12 languages in error messages, in the titles of the read and write windows and in the progress line («Reading… 90%»).
- **Retevis, 8 new models derived from the manufacturer's programs**: RT17, RT617, RT67, RT667, RB635 and RT618 (channels and settings); B3S and B63S (channels and 9 settings).
- **Programming password**: it no longer stops reading or writing on the Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, the Bajeton DM-5000 and the Baofeng BF-T17 / BF-T18 / GT-18 family; the password stays as it is.
- **Baofeng UV-5R5**: now in the list of models, under the UV-5R tab.

### Notes
- The fix for writing after the backup has been tested with simulated radios, not yet on real hardware.
- None of the 8 Retevis models has been tested on real hardware: read only first. The B3S and B63S answer like a Baofeng UV-5R: the tab must be chosen by hand.

## IU0VYT Flash 4.47.0

### What's new
- **Retevis, 24 new models derived from the manufacturer's programs**: B3B, B63B, RT22P, RT622P, RB666, RB666P (same channel memory as the new version of the H777); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (T18 family); RB65, RB66, RB66P (one frequency and one tone per channel). Connection, reading and writing are rewritten from scratch and checked against the factory data files of the programs. The RB66 and RB66P, and the RB669, RT68H and RT668H, answer with the same code: the right tab must be chosen by hand.
- **Settings of the 24 Retevis models**: 241 items in all (squelch, time-out timer, VOX, scan, voice prompt, battery save, beep, side keys…). Only the items that the program of the model shows are offered; the values of the 24 factory files are all allowed choices.
- **Programming password**: on the 24 Retevis models and on the new version of the Retevis H777 it does not stop reading or writing, as in CHIRP (the manufacturer's program stops instead, if the password is not the one typed by the user). It is an item of the settings, in clear: it can be seen, changed and removed. Length and characters are those of the manufacturer's program: 6 characters (3 for RB45, RB645, RB47 and RB66; 4 for RB66P), digits and letters (digits only for RB65 and RB66). For B3H, B63H, RB45, RB645, RB66 and RB666, whose program does not show the password box, a warning says so.
- **Settings for radios that only had channels**: AnyTone family (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 and DMR-6X2 PRO: 27 items, from the memory descriptions of qdmr and dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 and MD-9600, Retevis RT3S and RT82 (the items of the Baofeng DM-1701); Radtel RT-880 and RT-950 Pro with the nicFW880 / nicFW950 firmware (17 items, from the author's documentation); TID TD-UV68 (the items of the TD-H8); Radtel RT-890 with the M7OCM firmware (53 items).
- **Test versions**: a copy with a number higher than the latest published stable version shows a warning bar («Test version (beta testing)…») and, only then, offers the following test version, always downloaded from GitHub. Users of the stable version do not see test versions.

### Notes
- None of the 24 Retevis radios has been tested on real hardware, neither for channels nor for settings: read only first, then one harmless setting. If the radio answers in an unexpected way the read stops with a message and nothing is written to the radio.
- With a programming password already set the program still tries to read and write, as CHIRP does: this has not been tested on a real radio.
- The RB66 and RB66P, and the RB669, RT68H and RT668H, answer with the same code: the right tab must be chosen by hand.
