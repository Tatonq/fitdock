# fitdock

โปรแกรมดูข้อมูลวิ่งจากนาฬิกา Garmin แค่เสียบสาย USB ไม่ต้องล็อกอิน Garmin Connect และข้อมูลอยู่ในเครื่องคุณเท่านั้น

> **สถานะ:** 0.1.0-alpha ใช้งานได้บน Ubuntu แล้ว ส่วนดึงข้อมูลจากนาฬิกาบน Windows กับ data field บนนาฬิกายังไม่ได้ทดสอบกับของจริง
> สเปกอยู่ที่ [`docs/spec.md`](docs/spec.md) แผน release และการทดสอบอยู่ที่ [`docs/release.md`](docs/release.md)

fitdock ไม่ได้เป็นของ Garmin และไม่ได้รับการรับรองจาก Garmin

## ทำอะไรได้

- เสียบนาฬิกาแล้วกด "ดึงรันใหม่" ปุ่มเดียว หรือเลือกโฟลเดอร์ หรือลากไฟล์ `.fit` มาวางที่หน้าต่าง
- ดูแต่ละรันได้ละเอียด: split รายกม. และราย lap, กราฟ pace / HR / cadence, ท่าวิ่ง, จดความรู้สึกและ RPE
- เทียบเป้าของ workout ในนาฬิกากับที่วิ่งได้จริงทีละขั้น
- ป้ายเตือนเมื่อหยุดวิ่งระหว่างทาง, HR เกินเป้า, HR ไม่ลงตอนพัก, วิ่งน้อยหรือเกินแผน
- ดูระยะรายสัปดาห์เทียบแผน และดูว่าที่ HR เดิม คุณวิ่งเร็วขึ้นหรือช้าลง (แยกรันเช้ากับเย็น)
- เวลาที่เร็วที่สุดของ 1, 5, 10 กม. และฮาล์ฟ คำนวณจากข้อมูลรายวินาที
- จดเรื่องที่นาฬิกาไม่รู้ เช่น ป่วย บริจาคเลือด เดินทาง แล้วดูคู่กับตัวเลขรายสัปดาห์
- คอมเครื่องเดียวใช้ได้หลายคน ข้อมูลแยกตามหมายเลขนาฬิกาเอง

ยังไม่ทำ: ล็อกอิน Garmin Connect, ซิงก์ขึ้นคลาวด์, เขียนไฟล์ลงนาฬิกา, แผนที่

มี data field สำหรับนาฬิกา (Connect IQ) ที่เตือนเรื่อง HR ระหว่างวิ่งอยู่ใน [`watch/`](watch/) สเปกอยู่ที่ [`docs/watch-datafield.md`](docs/watch-datafield.md)

## รองรับ

| | |
|---|---|
| ระบบ | Windows 10 / 11, Ubuntu 22.04 / 24.04 |
| นาฬิกา | ทดสอบกับ Forerunner 265 แล้ว รุ่นอื่นที่ต่อแบบ MTP น่าจะใช้ได้แต่ยังไม่ได้ลอง |

โปรแกรมอ่านได้เฉพาะข้อมูลที่เก็บในตัวนาฬิกา ส่วน Training Readiness, การนอน, HRV status และกราฟ VO2max ย้อนหลัง Garmin คำนวณบน Garmin Connect จึงไม่มีในโปรแกรมนี้

## ใช้จากบรรทัดคำสั่ง

```bash
fitdock --version
fitdock --import <โฟลเดอร์ที่มีไฟล์ .fit>   # นำเข้าโดยไม่เปิดหน้าต่าง
fitdock --selftest <โฟลเดอร์>               # ทดสอบการอ่านไฟล์ในคลังชั่วคราว
```

## เครื่องมือที่ใช้

| ส่วน | ใช้ |
|---|---|
| โปรแกรม | [Wails v2](https://wails.io) (Go) |
| หน้าจอ | React + Vite + TypeScript + Tailwind, ไอคอน lucide |
| กราฟ | uPlot |
| อ่านไฟล์ .fit | [`muktihari/fit`](https://github.com/muktihari/fit) |
| ฐานข้อมูล | SQLite (`modernc.org/sqlite`) |
| อ่านนาฬิกา | Windows ผ่าน Windows Portable Devices, Ubuntu ผ่าน GVFS |

## พัฒนา

### ต้องมี

- Go 1.26 ขึ้นไป (ตาม `go.mod`)
- Node.js 22 ขึ้นไป
- Wails CLI รุ่นเดียวกับใน `go.mod`
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
  ```
- บน Ubuntu ต้องมีไลบรารีของหน้าต่างโปรแกรม และ NSIS ถ้าจะทำตัวติดตั้ง Windows
  ```bash
  sudo apt install libwebkit2gtk-4.1-dev libgtk-3-dev nsis
  ```

เช็กความพร้อมด้วย `wails doctor`

### รัน ทดสอบ และ build

```bash
wails dev -tags webkit2_41                   # รันแบบพัฒนา (Ubuntu ที่ใช้ webkit2gtk-4.1)
go vet ./... && go test ./...                # ทดสอบฝั่ง Go
cd frontend && npm run typecheck && npm run lint && npm test -- --run
wails build -tags webkit2_41                 # build สำหรับ Ubuntu
wails build -platform windows/amd64 -nsis    # build ตัวติดตั้ง Windows จาก Ubuntu
```

เทสที่ใช้ไฟล์จากนาฬิกาจริงอ่านจาก `testdata/local/` ซึ่งไม่ขึ้น repo เพราะมีพิกัด GPS และข้อมูลสุขภาพ ถ้าไม่มีไฟล์ เทสพวกนั้นจะข้ามไปเอง

### โครงโปรเจกต์

```
fitdock/
├── main.go, cli.go      # เริ่มโปรแกรม และคำสั่ง --version / --import / --selftest
├── app.go, views.go     # ฟังก์ชันที่หน้าจอเรียก
├── internal/
│   ├── device/          # อ่านนาฬิกา (Windows / Ubuntu / โฟลเดอร์)
│   ├── fitx/            # อ่านไฟล์ .fit
│   ├── analysis/        # split, การหยุด, ป้ายเตือน, เวลาที่เร็วที่สุด
│   ├── store/           # SQLite และคลังไฟล์
│   └── config/          # ค่าเกณฑ์ของป้ายเตือน
├── frontend/            # หน้าจอ React
├── watch/               # data field บนนาฬิกา (Connect IQ)
├── build/               # ไอคอน ตัวติดตั้ง Windows และ .deb
└── docs/                # สเปก แผน release และงานที่แบ่งไว้ให้ agent
```

## ข้อมูลเก็บไว้ที่ไหน

| ระบบ | ตำแหน่ง |
|---|---|
| Windows | `%APPDATA%\fitdock` |
| Ubuntu | `~/.local/share/fitdock` |

ในโฟลเดอร์นี้มีไฟล์ `.fit` ต้นฉบับแยกตามหมายเลขนาฬิกา และฐานข้อมูล `fitdock.db` ลบทิ้งได้ทุกเมื่อ โปรแกรมไม่เขียนอะไรลงนาฬิกา

## ปัญหาที่พบบ่อย

| อาการ | ลองทำ |
|---|---|
| หานาฬิกาไม่เจอ | ใช้สายที่มากับนาฬิกา (บางสายชาร์จได้อย่างเดียว) ปลดล็อกนาฬิกา และตั้ง USB Mode เป็น MTP |
| Windows หานาฬิกาไม่เจอ | ปิด Garmin Express ก่อน เพราะอาจจับนาฬิกาไว้ |
| Windows เตือนตอนติดตั้ง | ไฟล์ติดตั้งยังไม่ได้เซ็นดิจิทัล กด "More info" แล้วกด "Run anyway" |
| อุณหภูมิสูงกว่าอากาศจริง | ค่ามาจากเซ็นเซอร์ที่ข้อมือ ไม่ใช่อุณหภูมิอากาศ |
| `wails dev` ขึ้น `[vite] failed to connect to websocket` | อัปเดตเป็นโค้ดล่าสุด ใน `frontend/vite.config.ts` ตั้งให้ hot-reload ต่อตรงไปที่ Vite แล้ว |
