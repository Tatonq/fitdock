# fitdock HR: data field บนนาฬิกา

สเปก: [`../docs/watch-datafield.md`](../docs/watch-datafield.md)

> **สถานะ:** เขียนโค้ดแล้ว **ยังไม่เคย compile** เพราะเครื่องพัฒนายังไม่มี Connect IQ SDK
> ชื่อ API ส่วน workout step ใน `source/FitdockField.mc` เขียนจากความจำ ต้องตรวจกับ SDK ก่อน (ดู BRIEF-07 ขั้นแรก)

| ไฟล์ | หน้าที่ |
|---|---|
| `source/HrLogic.mc` | ตรรกะล้วน: OK / HIGH / LOW / REC / REC SLOW ไม่เรียก API ของนาฬิกา |
| `source/FitdockField.mc` | อ่าน HR และขั้น workout จากนาฬิกา แล้ววาด 2 บรรทัด |
| `source/FitdockApp.mc` | จุดเริ่มแอป, โหลดตั้งค่าใหม่เมื่อแก้ในแอป Garmin Connect |
| `test/HrLogicTest.mc` | unit test 9 กรณี รวมตัวอย่างรัน 2 ธ.ค. (รอบ 1 ไม่ขึ้น, รอบ 2 ขึ้น REC SLOW) |
| `resources/` | ข้อความ, ตั้งค่า (ค่าเริ่มต้นตรงกับโปรแกรมเดสก์ท็อป), ไอคอน |

## Build และทดสอบ

ต้องติดตั้ง SDK และ developer key ก่อน ตาม `docs/watch-datafield.md` ข้อ 9 (เก็บ key นอก repo)

```bash
cd watch
# build สำหรับนาฬิกา
monkeyc -f monkey.jungle -d fr265 -y ~/keys/developer_key.der -o bin/fitdock.prg
# unit test ใน simulator
monkeyc -f monkey.jungle -d fr265 -y ~/keys/developer_key.der --unit-test -o bin/test.prg
connectiq &
monkeydo bin/test.prg fr265 -t
```

ลองกับรันจริงใน simulator: เมนู Simulation → FIT Data → Playback แล้วเลือกไฟล์ .fit (เช่น รัน 2 ธ.ค.) ดูเกณฑ์ใน `docs/watch-datafield.md` ข้อ 8
