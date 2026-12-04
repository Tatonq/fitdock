# BRIEF-06: GitHub Actions, .deb และตัวติดตั้ง Windows

**Goal:** ทุก PR ถูกทดสอบและ build บน Windows, Ubuntu 22.04, Ubuntu 24.04 อัตโนมัติ และ tag `v*` สร้าง draft release พร้อมไฟล์ติดตั้งและ checksum

branch: `feature/06-ci-release` · ต้องมี BRIEF-02 แล้ว (มีหน้าจอให้ build)

**สถานะ (4 ธ.ค. 2026):** `ci.yml` ผ่านบน `develop` ครบ 3 ระบบ · `release.yml` เขียนแล้วแต่ยังไม่เคยรัน (ทดสอบด้วย tag alpha ตาม `docs/release.md` ข้อ 3)

## อ่านก่อน
- `AGENTS.md`
- `docs/release.md` ทั้งไฟล์ (ร่าง workflow อยู่ข้อ 5)

## ขอบเขต
- `.github/workflows/ci.yml` ตามร่างใน `docs/release.md` ข้อ 5
- `.github/workflows/release.yml` ตามโครงใน `docs/release.md` ข้อ 5: ฉีดเวอร์ชันจาก tag, ใส่เลขไฟล์ลง `wails.json`, build, ทำ zip portable / .deb, smoke test ตามข้อ 4.4, `SHA256SUMS.txt`, draft release (`--prerelease` ถ้า tag มี `-`)
- `build/linux/nfpm.yaml` สำหรับ .deb 2 แบบ (webkit2gtk-4.0 / 4.1) พร้อมไฟล์ `.desktop` และไอคอน
- `main.go`: ตัวแปร `version`, `commit`, `date` สำหรับ `-ldflags` (ถ้า BRIEF-01 ยังไม่ได้ทำ)
- เช็กขนาดตัวติดตั้ง Windows ไม่เกิน 20 MB ถ้าเกินให้ job fail

## ห้าม
- ใส่ secret หรือใบรับรองใด ๆ ลงไฟล์ workflow
- ให้ workflow publish release เอง (draft เท่านั้น)
- ใช้ไฟล์ .fit จริงใน CI (ใช้ได้เฉพาะไฟล์ตัวอย่างที่ลบพิกัดแล้วและผู้ดูแลอนุญาตแล้ว ถ้ายังไม่มี ให้ `--selftest` ข้ามขั้นที่ต้องใช้ไฟล์)

## เกณฑ์ผ่าน (yes/no)
1. ไฟล์ YAML ถูก syntax (`actionlint` ถ้าผู้ดูแลติดตั้งไว้ ไม่งั้นรายงานว่ายังไม่ได้ตรวจ)?
2. action ทุกตัวปักเวอร์ชัน และ Wails CLI ปักเวอร์ชันตรงกับ `go.mod`?
3. tag `v0.1.0-alpha.1` ได้ `VERSION=0.1.0-alpha.1` และ `FILEVER=0.1.0` (มีสคริปต์หรือขั้นที่ทดสอบได้ในเครื่อง)?
4. `nfpm pkg` สร้าง .deb ได้ในเครื่อง (ถ้าผู้ดูแลติดตั้ง nfpm ไว้)?

**codex รัน GitHub Actions ไม่ได้** ให้รายงานว่าส่วนไหนตรวจได้ในเครื่อง ส่วนไหนต้องรอ CI จริง

## ผู้ดูแลต้องทดสอบ
- push branch → CI ผ่านทั้ง 3 ระบบ
- push tag `v0.1.0-alpha.1` บน `test` → ได้ draft pre-release พร้อม 4 ไฟล์ + `SHA256SUMS.txt`
- โหลด `setup.exe` ไปติดตั้งบน Windows จริง
