# fitdock

โปรแกรมเดสก์ท็อปสำหรับดูข้อมูลวิ่งจากนาฬิกา Garmin แค่เสียบสาย USB
ไม่ต้องล็อกอิน Garmin Connect และข้อมูลไม่ออกจากเครื่อง

> **สถานะ:** กำลังออกแบบ ยังไม่มีโค้ด ดูสเปกเต็มที่ [`docs/spec.md`](docs/spec.md) และแผน release / การทดสอบที่ [`docs/release.md`](docs/release.md)

fitdock ไม่ได้เป็นของ Garmin และไม่ได้รับการรับรองจาก Garmin

---

## ทำอะไรได้ (ตามแผน)

- **ดึงรันจากนาฬิกา** เสียบสายแล้วกดปุ่มเดียว หรือเลือกโฟลเดอร์ / ลากไฟล์ `.fit` มาวาง
- **ดูรายละเอียดรัน** split รายกม. กราฟ pace / HR / cadence ท่าวิ่ง และแผนที่ (เปิดเองได้)
- **แผนเทียบของจริง** เทียบเป้าของ workout ในนาฬิกากับที่วิ่งได้ทีละขั้น
- **ป้ายเตือน** หยุดวิ่งกี่ครั้ง, HR เกินเป้า, ช่วงพักที่ HR ไม่ลง
- **แนวโน้ม** ระยะรายสัปดาห์เทียบแผน และ pace ที่ HR เดียวกันเปลี่ยนไปยังไง
- **สถิติ** best effort 1 / 5 / 10 / 21.1 กม. คำนวณจากข้อมูลจริง
- **บันทึกนอกนาฬิกา** เช่น ป่วย, บริจาคเลือด, เดินทาง แสดงบนกราฟ
- **หลายคนใช้เครื่องเดียว** แยกข้อมูลตามหมายเลขนาฬิกาอัตโนมัติ

### ไม่ทำในเวอร์ชันแรก
ล็อกอิน Garmin Connect, ซิงก์ขึ้นคลาวด์, เขียนไฟล์ลงนาฬิกา

Data field บนนาฬิกา (Connect IQ) ที่เตือนระหว่างวิ่ง มีสเปกแยกที่ [`docs/watch-datafield.md`](docs/watch-datafield.md)

## รองรับ

| | |
|---|---|
| ระบบ | Windows 10 / 11, Ubuntu |
| นาฬิกา | ทดสอบแล้วกับ Forerunner 265 รุ่นอื่นที่ต่อแบบ MTP น่าจะใช้ได้แต่ยังไม่ได้ทดสอบ |

ข้อมูลที่อ่านจากนาฬิกาได้มีแค่ที่เก็บในตัวเครื่อง Training Readiness, การนอน, HRV status และกราฟ VO2max ย้อนหลังอยู่บน Garmin Connect เท่านั้น จึงไม่มีในโปรแกรมนี้

## เครื่องมือ

| ส่วน | ใช้ |
|---|---|
| โปรแกรม | [Wails v2](https://wails.io) (Go) |
| หน้าจอ | React + Vite + TypeScript + Tailwind + shadcn |
| กราฟ | uPlot |
| ถอดไฟล์ .fit | [`muktihari/fit`](https://github.com/muktihari/fit) |
| ฐานข้อมูล | SQLite (`modernc.org/sqlite`) |
| อ่านนาฬิกา | Windows: Windows Portable Devices API · Ubuntu: GVFS |

---

## พัฒนา

### ต้องมี

- Go 1.26+ (ตาม `go.mod`)
- Node.js 22+
- Wails CLI
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- Ubuntu: ไลบรารีสำหรับหน้าต่างโปรแกรม และ NSIS สำหรับทำตัวติดตั้ง Windows
  ```bash
  sudo apt install libwebkit2gtk-4.1-dev libgtk-3-dev nsis
  ```

ตรวจความพร้อมด้วย `wails doctor`

### รันและ build

ใช้ได้หลังตั้งโปรเจกต์ (ขั้นที่ 1 ใน [`docs/spec.md`](docs/spec.md#7-ลำดับงานและเกณฑ์ผ่าน))

```bash
# รันแบบพัฒนา (Ubuntu ที่ใช้ webkit2gtk-4.1 ต้องใส่ tag นี้)
wails dev -tags webkit2_41

# build สำหรับ Ubuntu
wails build -tags webkit2_41

# build ตัวติดตั้ง Windows (.exe) จาก Ubuntu
wails build -platform windows/amd64 -nsis
```

### โครงโปรเจกต์ (ตามแผน)

```
fitdock/
├── main.go, app.go      # เริ่มโปรแกรม และฟังก์ชันที่หน้าจอเรียก
├── internal/
│   ├── device/          # อ่านนาฬิกา (Windows / Ubuntu / โฟลเดอร์)
│   ├── fitx/            # ถอดไฟล์ .fit
│   ├── analysis/        # split, การหยุด, ป้ายเตือน, best effort
│   ├── store/           # SQLite และคลังไฟล์
│   └── config/          # ค่าเริ่มต้นของกติกาป้ายเตือน
├── frontend/            # React + Vite
├── build/               # ไอคอน, ตั้งค่าตัวติดตั้ง
└── docs/spec.md         # สเปกเต็ม
```

## ข้อมูลเก็บไว้ที่ไหน

| ระบบ | ตำแหน่ง |
|---|---|
| Windows | `%APPDATA%\fitdock` |
| Ubuntu | `~/.local/share/fitdock` |

เก็บไฟล์ `.fit` ต้นฉบับแยกตามหมายเลขนาฬิกา และฐานข้อมูล `fitdock.db` ลบโฟลเดอร์นี้ได้ทุกเมื่อ ข้อมูลในนาฬิกาไม่ถูกแตะต้อง

## ปัญหาที่พบบ่อย

| อาการ | ลอง |
|---|---|
| หานาฬิกาไม่เจอ | ใช้สายที่มากับนาฬิกา (บางสายชาร์จได้อย่างเดียว) และปลดล็อกนาฬิกา |
| Windows หานาฬิกาไม่เจอ | ปิด Garmin Express ก่อน เพราะอาจจับนาฬิกาไว้ |
| Windows เตือนตอนติดตั้ง | ไฟล์ติดตั้งยังไม่ได้เซ็นดิจิทัล กด "More info" แล้ว "Run anyway" |
| อุณหภูมิสูงกว่าอากาศจริง | ค่ามาจากเซ็นเซอร์ที่ข้อมือ ไม่ใช่อุณหภูมิอากาศ |
