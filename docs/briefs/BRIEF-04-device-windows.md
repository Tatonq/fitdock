# BRIEF-04: ดึงรันจากนาฬิกาบน Windows (WPD)

**Goal:** บน Windows 10/11 โปรแกรมเจอนาฬิกา Garmin ที่ต่อแบบ MTP ผ่าน Windows Portable Devices API แล้วคัดลอกเฉพาะไฟล์ใหม่เข้าคลัง โดยไม่ต้องลงไดรเวอร์เพิ่มและไม่ใช้ PowerShell

branch: `feature/04-device-windows` · ต้องมี BRIEF-01 แล้ว

**สถานะ (4 ธ.ค. 2026):** เขียนแล้ว อยู่ใน `develop` · `GOOS=windows go vet` และ CI build บน windows-latest ผ่าน · **ยังไม่เคยรันกับนาฬิกาจริง** ลำดับ vtable ของ COM ยังไม่ได้ยืนยัน ต้องทำส่วน "ผู้ดูแลต้องทดสอบ" ด้านล่าง

## อ่านก่อน
- `AGENTS.md`
- `docs/spec.md` ข้อ 6 (อ่านนาฬิกา Windows) และ ข้อ 8 (ความเสี่ยง)
- `internal/device/device.go` (interface ที่ BRIEF-03 ใช้) ถ้ายังไม่มี ให้สร้าง interface เดียวกันให้ทั้งสองระบบใช้

## ผู้ดูแลเตรียมไว้ก่อน (codex ไม่มีเน็ต)
- `go get github.com/go-ole/go-ole` แล้ว `go mod tidy`

## ขอบเขต
- `internal/device/wpd_windows.go` (build เฉพาะ Windows, ไม่ใช้ cgo)
  - เปิด `IPortableDeviceManager` ไล่หาอุปกรณ์ที่ผู้ผลิตหรือชื่อมี "Garmin"
  - เปิดอุปกรณ์แบบ **อ่านอย่างเดียว** เดินโฟลเดอร์ `Internal Storage/GARMIN/` หา `Activity`, `Workouts`, `Schedule`, `Totals`
  - อ่านไฟล์ผ่าน resource stream แล้วเขียนลงคลัง คัดลอกเฉพาะชื่อที่ยังไม่มี
  - ถ้า go-ole ไม่มี interface ที่ต้องใช้ ให้นิยาม vtable เอง แยกไว้ในไฟล์ `wpd_com_windows.go`
- ข้อความ error ที่ช่วยผู้ใช้: ไม่เจอเครื่อง, เครื่องถูกโปรแกรมอื่นจับไว้ (แนะนำให้ปิด Garmin Express), สายชาร์จอย่างเดียว
- แยกตรรกะที่ไม่ผูก COM (เลือกไฟล์ใหม่, จับคู่ชื่อโฟลเดอร์) ไว้ในไฟล์ที่เทสบน Linux ได้

## ห้าม
- ใช้ PowerShell, `exec.Command` เรียกโปรแกรมภายนอก
- ใช้ WinUSB/libusb หรืออะไรที่เปลี่ยนไดรเวอร์
- เขียนหรือลบไฟล์ในนาฬิกา

## เกณฑ์ผ่าน (yes/no)
1. `CGO_ENABLED=0 GOOS=windows go build ./...` ผ่าน?
2. `GOOS=windows go vet ./...` ผ่าน?
3. ตรรกะที่ไม่ผูก COM มี unit test และรันบน Linux ผ่าน?
4. ไม่มี `exec.Command` ใน `internal/device` (`grep -rn "exec.Command" internal/device` ว่าง)?
5. `go test ./...` บน Linux ไม่มีตัวใหม่แดงเทียบ baseline?

**งานนี้ codex ทดสอบจริงไม่ได้** ให้รายงานชัด ๆ ว่าส่วนไหนเขียนตามเอกสาร API ([จำมา]) และยังไม่ได้รันบน Windows

## ผู้ดูแลต้องทดสอบ (เครื่อง Windows จริง)
- Windows 11 และ Windows 10: เสียบ Forerunner 265 → กด "ดึงรันใหม่" → ได้ไฟล์ครบ → กดซ้ำได้ 0 ไฟล์ใหม่
- เปิด Garmin Express ค้างไว้ → ขึ้นข้อความให้ปิด
- ระหว่างดึง Windows Explorer ยังเปิดดูนาฬิกาได้ตามปกติหลังโปรแกรมปิด
