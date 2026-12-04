# BRIEF-07: data field บนนาฬิกา (Connect IQ)

**Goal:** data field บน Forerunner 265 แสดง HR และสถานะ `OK / HIGH / LOW / REC / REC SLOW` ตามเป้าของขั้น workout หรือเพดานรันเบา ตามสเปกใน `docs/watch-datafield.md`

branch: `feature/07-watch-datafield` · อิสระจาก BRIEF อื่น

**สถานะ (4 ธ.ค. 2026):** เขียนแล้ว อยู่ใน `develop` · **ยังไม่เคย compile** เพราะยังไม่ได้ติดตั้ง Connect IQ SDK ต้องตรวจชื่อ API, รัน `watch/test/HrLogicTest.mc` และ simulator playback

## อ่านก่อน
- `AGENTS.md`
- `docs/watch-datafield.md` ทั้งไฟล์

## ผู้ดูแลเตรียมไว้ก่อน (codex ไม่มีเน็ต)
1. ติดตั้ง Connect IQ SDK + device Forerunner 265 ตาม `docs/watch-datafield.md` ข้อ 9
2. สร้าง developer key ไว้**นอก repo** แล้วบอก path ใน prompt
3. ยืนยันว่า `monkeyc --version` ทำงาน และบอก path ของ SDK ใน prompt

## ขั้นแรกก่อนเขียนโค้ด (ตอบด้วยการเปิดเอกสาร SDK ในเครื่อง)
ตอบเป็น [ยืนยันแล้ว] พร้อม path ไฟล์ใน SDK ที่เปิดดู:
1. API level ของ Forerunner 265 คือเท่าไหร่
2. data field อ่านขั้น workout ปัจจุบันและเป้า HR ได้ไหม ด้วย API อะไร
3. data field สั่นเตือนได้ไหม
4. หน่วยความจำสูงสุดของ data field บนรุ่นนี้

ถ้าข้อ 2 หรือ 3 ทำไม่ได้ ให้ทำตามทางสำรองในสเปก (ใช้เพดานจากตั้งค่า / แสดงด้วยสีอย่างเดียว) และรายงาน

## ขอบเขต
- โครงโฟลเดอร์ `watch/` ตามสเปกข้อ 7
- `HrLogic.mc`: ตรรกะล้วนทั้งหมด (สถานะ, ช่วงเป้า, การนับเวลา 15 วินาที, การลดของ HR ในช่วงพัก) **ห้ามเรียก API ของนาฬิกา** รับค่าเป็นพารามิเตอร์
- `FitdockField.mc`: อ่านค่าจากนาฬิกา ส่งเข้า `HrLogic` แล้ววาด 2 บรรทัด
- ตั้งค่าตามสเปกข้อ 4 ผ่าน `resources/settings`
- `test/HrLogicTest.mc`: unit test (`:test`) ครอบทุกสถานะ

## ไม่ทำในงานนี้
บันทึกลงไฟล์รัน (สเปกข้อ 5), รุ่นอื่นนอกจาก Forerunner 265

## เกณฑ์ผ่าน (yes/no)
1. ตอบคำถาม 4 ข้อในขั้นแรกพร้อม path อ้างอิงใน SDK?
2. `monkeyc` build สำหรับ `fr265` ผ่านโดยไม่มี warning ใหม่?
3. `HrLogic.mc` ไม่มีการเรียก `Toybox.Activity`, `Toybox.Sensor` หรือ `Toybox.Graphics` (`grep` ยืนยัน)?
4. มี unit test ครอบ: OK, HIGH หลัง 15 วินาที, ไม่ HIGH ถ้าเกินแค่ 10 วินาที, LOW, REC, REC SLOW หลัง 60 วินาทีที่ลดไม่ถึง 15, ไม่มีสัญญาณ HR?
5. ค่าเกณฑ์ทุกตัวมาจากตั้งค่า ไม่เขียนเลขในโค้ด?

**codex เปิด simulator ไม่ได้** unit test ของ Monkey C รันผ่าน simulator ให้รายงานคำสั่งที่ผู้ดูแลต้องรัน

## ผู้ดูแลต้องทดสอบ
- รัน unit test ใน simulator
- Simulator เล่นไฟล์ `2026-12-02-18-03-51.fit`: ช่วงพักหลังรอบ 2 ขึ้น `REC SLOW` · ช่วงพักหลังรอบ 1 ไม่ขึ้น
- Simulator เล่นไฟล์ `2026-12-01-17-35-50.fit` ตั้งเพดาน 148: ขึ้น `HIGH` ช่วง km 5–6
- ลงนาฬิกาจริง วิ่งรันเบา 1 ครั้ง
