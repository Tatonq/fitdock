# BRIEF-01: แกน Go (ถอด .fit, วิเคราะห์, ฐานข้อมูล, นำเข้าจากโฟลเดอร์)

**Goal:** นำเข้าไฟล์ .fit จากโฟลเดอร์เข้าคลังของ fitdock แล้วได้สรุปรัน, split, ขั้น workout และป้ายเตือนที่ถูกต้อง ตรวจได้ด้วย `go test` และ `fitdock --selftest`

branch: `feature/01-core`

## อ่านก่อน
- `AGENTS.md`
- `docs/spec.md` ข้อ 3 (ข้อมูลในไฟล์รัน), ข้อ 5 (ป้ายเตือน), ข้อ 6 (สถาปัตยกรรม, คลังข้อมูล, ตาราง)

## ผู้ดูแลเตรียมไว้ก่อน (codex ไม่มีเน็ต)
1. ตั้งโปรเจกต์ Wails แบบ React + TypeScript ที่ root ของ repo (`wails init -n fitdock -t react-ts` แล้วย้ายไฟล์ขึ้น root) และ `npm install` ใน `frontend/`
2. `go get github.com/muktihari/fit modernc.org/sqlite` แล้ว `go mod tidy`
3. คัดลอกไฟล์ตัวอย่างลง `testdata/local/` (ถูก ignore):
   - `2026-12-02-18-03-51.fit` (MP 2×4 มี workout)
   - `2026-11-29-05-13-45.fit` (รันยาวที่หยุดหลายครั้ง)
   - `2026-12-01-17-35-50.fit` (รันเบา)
   - ไฟล์ตัดครึ่ง: `head -c 20000 2026-12-02-18-03-51.fit > truncated.fit`
4. ยืนยันว่า `go build ./...` ผ่านก่อนส่งงาน

**สถานะการเตรียม (4 ธ.ค. 2026):** ข้อ 1–4 ทำแล้ว [ยืนยันแล้ว] บน branch `feature/01-core` · `tools.go` (build tag `tools`) ปักไลบรารีไว้ใน `go.mod` ให้ลบเมื่อโค้ดจริง import แล้ว

## ไลบรารี .fit: ใช้ `github.com/muktihari/fit` v0.28.7 [ยืนยันแล้ว 4 ธ.ค. 2026]

ตัดสินแล้ว ห้าม codex เปลี่ยนไลบรารีเอง

**ทำไม:** ลอง `tormoder/fit v0.15.0` แล้ว ค่าตรงแต่ `fit.ActivityFile` ไม่มี `workout_step` จึงทำหน้าแผนเทียบของจริงไม่ได้ ส่วน `muktihari/fit` อ่านได้ครบ

**วิธีใช้ที่ทดลองแล้ว:** `decoder.New(f)` → วน `dec.Next()` / `dec.Decode()` → `filedef.NewActivity(fit.Messages...)` ได้ `Sessions`, `Laps`, `Records`, `WorkoutSteps`, `FileId`

**ผลที่ได้กับไฟล์ตัวอย่าง:**

| ไฟล์ | ผล |
|---|---|
| `2026-12-02-18-03-51.fit` | ระยะ 11641.54 · HR 155/172 · 15 lap · 4431 record · lap index 2–4 = 350.301 / 353.335 / 334.558 วินาที · ถอดใน ~17 ms |
| | step 0 `Warmup 12 min` (warmup) · step 1 `Rep 1360s 155-170bpm` (active, heart_rate 155–170) · step 2 `Jog 400s` (recovery) · step 3 repeat 2 รอบ · step 4 `Cooldown 5 min` |
| `2026-11-29-05-13-45.fit` | ระยะ 16262.33 · 18 lap · 4 step (มี step MP ที่วิ่งไม่ถึงเพราะหยุดก่อน) |
| `2026-12-01-17-35-50.fit` | ระยะ 5247.89 · 9 lap · step 1 `Run 3200s 120-158bpm` (heart_rate 120–158) |
| `truncated.fit` | คืน error `decode message [byte pos: 19949]: EOF` ไม่ panic |
| ทุกไฟล์ | `FileId.SerialNumber` = 3528758183 |

**ข้อควรระวังจากผลจริง:**
- `DurationValue` ของขั้นแบบเวลาเป็น **มิลลิวินาที** (`1360000` = 1360 วินาที)
- ค่าที่ไม่มีข้อมูลเป็น sentinel เช่น `4294967295` สำหรับ uint32 และ `...Invalid(255)` ต้องแปลงเป็น "ไม่มีค่า" ไม่ใช่ตัวเลข
- `CustomTargetValueLow/High` ของเป้า HR ได้ค่า 155 / 170 ตรงกับชื่อขั้น ตามสเปก FIT ค่า HR แบบ bpm อาจถูกบวก 100 ให้เช็กกับทั้ง 3 ไฟล์ว่าตรงชื่อขั้นทุกครั้ง ถ้าเจอค่าที่ไม่ตรง ให้หยุดแล้วรายงาน
- ขั้น repeat (`repeat_until_steps_cmplt`) ต้องคลี่เป็นลำดับขั้นจริงก่อนจับคู่กับ lap

## ขอบเขต

| แพ็กเกจ | ทำอะไร |
|---|---|
| `internal/config` | ค่าเกณฑ์ป้ายเตือนทั้งหมดตาม spec ข้อ 5 |
| `internal/fitx` | `Decode(path) (*Activity, error)`: session, lap, record (เวลา, ระยะ, HR, ความเร็ว, cadence, กำลัง, อุณหภูมิ), workout step, หมายเลขเครื่อง · ไฟล์เสียคืน error ไม่ panic · ไม่อ่านพิกัด GPS เข้า struct ในงานนี้ |
| `internal/analysis` | split รายกม., เวลาที่วิ่งจริง, การหยุด, ป้ายเตือนทุกข้อใน spec ข้อ 5, best effort 1/5/10/21.1 กม. |
| `internal/store` | สร้างคลังตาม spec ข้อ 6 (ฐานข้อมูล + โฟลเดอร์ `devices/<serial>/`), ตารางตาม spec, migration ด้วย `meta.schema_version`, นำเข้าซ้ำไม่เพิ่มข้อมูล (เช็ก sha256) |
| `internal/device/folder.go` | นำเข้าจากโฟลเดอร์ที่มี `.fit` (รวมโฟลเดอร์ย่อย `Activity/`) |
| `main.go` | flag `--version` และ `--selftest <dir>` ทำงาน **ก่อนเริ่ม Wails** และไม่เปิดหน้าต่าง · `--selftest` นำเข้าลงคลังชั่วคราว ตรวจค่า golden แล้วจบด้วย exit code 0/1 |

ตำแหน่งคลังให้ override ได้ด้วย env `FITDOCK_DATA_DIR` (ใช้ในเทส)

## ไม่ทำในงานนี้
หน้าจอ React, ดึงจากนาฬิกา (03, 04), แผนที่ / พิกัด GPS, ไฟล์ `Workouts/`, `Schedule.fit`, `Totals.fit`

## ค่า golden (ใช้เขียนเทส)

ค่าที่ **[ยืนยันแล้ว]** จาก Garmin Connect และจากการถอดไฟล์ด้วย fitparse เมื่อ 4 ธ.ค. 2026:

| ไฟล์ | ค่า |
|---|---|
| `2026-12-02-18-03-51.fit` | ระยะ 11641.54 ม. · HR เฉลี่ย 155 สูงสุด 172 · 15 lap · lap งานหลักรอบแรก 3 กม.แรกใช้ 350.301, 353.335, 334.558 วินาทีต่อ 1000 ม. (5:50, 5:53, 5:35) · ขั้น workout index 1: `Rep 1360s 155-170bpm` เวลา 1360 วินาที HR 155–170 · ขั้น index 2: `Jog 400s` |
| `2026-11-29-05-13-45.fit` | ระยะ 16262.33 ม. |

ค่าที่ **[อนุมาน]** ต้องรายงานผลจริง ห้ามปรับเกณฑ์ให้เทสผ่าน:
- รัน 2 ธ.ค.: ป้าย "พักไม่ลง" ขึ้นที่ช่วงพักหลังรอบ 2 และไม่ขึ้นที่ช่วงพักหลังรอบ 1
- รัน 29 พ.ย.: ป้าย "หยุด X ครั้ง" X > 0

ถ้าผลจริงต่างจากค่าข้างบน ให้หยุดแล้วรายงานตัวเลขจริงพร้อมคำสั่ง ผู้ดูแลจะตัดสินว่าแก้เกณฑ์หรือแก้โค้ด

## เกณฑ์ผ่าน (yes/no)
1. `go vet ./...` และ `GOOS=windows go vet ./...` ผ่าน?
2. เทส golden ทุกค่าที่ [ยืนยันแล้ว] ผ่าน?
3. เทสใน `testdata/local/` `t.Skip` เมื่อไม่มีไฟล์ (ทดสอบโดยย้ายโฟลเดอร์ออกชั่วคราว)?
4. ไฟล์ตัดครึ่งคืน error และไม่ panic?
5. นำเข้าโฟลเดอร์เดิม 2 ครั้ง จำนวนรันในฐานข้อมูลเท่าเดิม?
6. `go run . --version` และ `go run . --selftest testdata/local` ทำงานโดยไม่เปิดหน้าต่าง?
7. ไม่มี cgo ใหม่ (`CGO_ENABLED=0 GOOS=windows go build ./internal/...` ผ่าน)?
8. ไม่มีตัวเลขเกณฑ์ป้ายเตือนอยู่นอก `internal/config`?
9. output ของเทสและรายงานไม่มีพิกัด GPS?

## ข้อจำกัดใน sandbox
เทสทั้งหมดในงานนี้ไม่ต้องใช้เน็ตหรือ TCP ถ้ามีตัวแดงใน sandbox ให้รายงานพร้อม output ผู้ดูแลรันซ้ำบนเครื่อง
