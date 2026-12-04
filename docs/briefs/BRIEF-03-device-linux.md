# BRIEF-03: ดึงรันจากนาฬิกาบน Ubuntu

**Goal:** บน Ubuntu เสียบนาฬิกาแล้วกดปุ่มเดียว โปรแกรมเจอนาฬิกาและคัดลอกเฉพาะไฟล์ใหม่จาก `GARMIN/Activity`, `Workouts`, `Schedule`, `Totals` เข้าคลัง

branch: `feature/03-device-linux` · ต้องมี BRIEF-01 แล้ว

## อ่านก่อน
- `AGENTS.md`
- `docs/spec.md` ข้อ 3, 4.1, 6 (อ่านนาฬิกา Ubuntu)

## ข้อเท็จจริงที่ทดสอบแล้วบนเครื่องจริง [ยืนยันแล้ว 4 ธ.ค. 2026]
- Forerunner 265 ในโหมด MTP ขึ้นเป็น USB `091e:50a1`
- GNOME เมาท์ให้อัตโนมัติที่ `/run/user/<uid>/gvfs/mtp:host=091e_50a1_<serial>/Internal Storage/GARMIN/`
- เมื่อ GVFS จับเครื่องอยู่ `jmtpfs` จะขึ้น "device is busy" จึงต้องอ่านผ่าน GVFS
- ถ้านาฬิกาอยู่ในโหมด Garmin (ไม่ใช่ MTP) จะขึ้นเป็น `091e:0003` และไม่มี path GVFS

## ขอบเขต
- `internal/device/gvfs_linux.go`
  - `ListDevices()`: หาโฟลเดอร์ใน `/run/user/<uid>/gvfs/` ที่ขึ้นต้น `mtp:host=091e_` คืนรุ่น (จาก `GARMIN/GarminDevice.xml`) และหมายเลขเครื่อง
  - `CopyNew(device, store)`: เทียบชื่อไฟล์กับคลังก่อน คัดลอกเฉพาะไฟล์ที่ยังไม่มี แล้วส่งเข้า import ของ `internal/store`
  - ถ้าไม่เจอเครื่อง คืน error ที่บอกสาเหตุที่พบบ่อย (สายชาร์จอย่างเดียว, นาฬิกาไม่ได้อยู่โหมด MTP, ยังไม่ปลดล็อก)
- binding `DetectDevices()`, `PullFromDevice(serial)` และปุ่ม "ดึงรันใหม่" ในหน้านำเข้า พร้อมแถบความคืบหน้า (นับไฟล์)

## ไม่ทำในงานนี้
Windows (BRIEF-04), เขียนไฟล์ลงนาฬิกา, ลบไฟล์ในนาฬิกา (**ห้ามแตะไฟล์ในนาฬิกานอกจากอ่าน**)

## เกณฑ์ผ่าน (yes/no)
1. เทสใช้โฟลเดอร์ปลอมใน `t.TempDir()` ที่จำลองโครง GVFS ครอบ: เจอเครื่อง, ไม่เจอเครื่อง, ดึงครั้งแรก, ดึงซ้ำไม่คัดลอกไฟล์เดิม?
2. ไม่มีโค้ดที่เปิดไฟล์ในนาฬิกาด้วยโหมดเขียน (ตรวจด้วย `grep -rn "O_WRONLY\|O_RDWR\|os.Create\|os.Remove" internal/device`)?
3. ไฟล์นี้ build เฉพาะ Linux และ `GOOS=windows go vet ./...` ยังผ่าน?
4. `go test ./...` ไม่มีตัวใหม่แดงเทียบ baseline?

## ผู้ดูแลต้องทดสอบ
- เสียบ Forerunner 265 → กด "ดึงรันใหม่" → ครั้งแรกได้ไฟล์ครบตามจำนวนใน `Activity/` → กดซ้ำได้ 0 ไฟล์ใหม่
- ถอดสายระหว่างดึง → โปรแกรมไม่ค้าง แจ้งว่าดึงไม่ครบ
