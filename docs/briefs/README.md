# งานสำหรับ codex: ลำดับและวิธีสั่ง

แบ่งงานเป็น BRIEF ทีละชิ้น ชิ้นละ 1 branch ส่งให้ codex ทีละชิ้น ผู้ดูแลตรวจ ทดสอบ และ commit เอง

## ลำดับ

```
01 core (Go) ──▶ 02 UI การวิ่ง ──▶ 03 ดึงจากนาฬิกา Ubuntu ──▶ 05 UI เมนูที่เหลือ ──▶ 06 CI + ตัวติดตั้ง
      │
      └──────▶ 04 ดึงจากนาฬิกา Windows (ทำคู่ขนานกับ 02–03 ได้)

07 data field บนนาฬิกา (อิสระ เริ่มได้ทุกเมื่อหลังติดตั้ง Connect IQ SDK)
```

| BRIEF | งาน | ต้องมีก่อน | ทดสอบจริงโดยผู้ดูแล | สถานะ 4 ธ.ค. 2026 |
|---|---|---|---|---|
| [01](BRIEF-01-core.md) | ตั้งโครง Go: ถอด .fit, วิเคราะห์, ฐานข้อมูล, นำเข้าจากโฟลเดอร์ | ผู้ดูแลตั้งโปรเจกต์ Wails + ไฟล์ตัวอย่าง | `go test` บนเครื่อง | เสร็จ อยู่ใน `develop` |
| [02](BRIEF-02-ui-runs.md) | หน้าจอนำเข้า + รายการรัน + รายละเอียดรัน | 01 | `wails dev` ดูหน้าจอ | เสร็จ อยู่ใน `develop` |
| [03](BRIEF-03-device-linux.md) | ดึงรันจากนาฬิกาบน Ubuntu | 01 | เสียบ Forerunner 265 | เสร็จ อยู่ใน `develop` |
| [04](BRIEF-04-device-windows.md) | ดึงรันจากนาฬิกาบน Windows | 01 | เครื่อง Windows + นาฬิกา | เขียนแล้ว อยู่ใน `develop` **ยังไม่เคยทดสอบกับนาฬิกาจริง** |
| [05](BRIEF-05-ui-rest.md) | เมนูแนวโน้ม, แผนซ้อม, สถิติ, บันทึก, ตั้งค่า | 02 | `wails dev` | เสร็จ อยู่ใน `develop` |
| [06](BRIEF-06-ci-release.md) | GitHub Actions, .deb, ตัวติดตั้ง Windows | 02 | push branch ดูผล CI | CI ผ่าน · `release.yml` ยังไม่เคยรัน |
| [07](BRIEF-07-watch-datafield.md) | data field บนนาฬิกา | Connect IQ SDK | simulator + นาฬิกาจริง | เขียนแล้ว อยู่ใน `develop` **ยังไม่เคย compile** (ยังไม่มี SDK) |

งาน 01–06 ผู้ดูแลเขียนเองโดยไม่ได้ส่งให้ codex ไฟล์ BRIEF จึงยังมีส่วน "ผู้ดูแลเตรียมไว้ก่อน" ที่ไม่ต้องทำแล้ว แต่ส่วน "ผู้ดูแลต้องทดสอบ" ของ 04 และ 07 ยังต้องทำ

## วิธีสั่ง codex

codex อ่าน `AGENTS.md` ที่ root ของ repo เองอัตโนมัติ กติกาบังคับจึงอยู่หัว prompt ทุกครั้ง

```bash
cd ~/work/github/fitdock
git checkout develop && git pull
git checkout -b feature/01-core

# ตรวจ config ก่อนยิงจริง (ไม่กินโทเคน)
codex mcp list -c mcp_servers.sentry.enabled=false

# รันแบบ foreground ห้ามครอบ nohup … &
codex exec -s workspace-write \
  -c mcp_servers.sentry.enabled=false \
  "ทำงานตาม docs/briefs/BRIEF-01-core.md ให้ครบ แล้วรายงานตามรูปแบบใน AGENTS.md"
```

ปิด MCP server ที่งานนี้ไม่ใช้ทุกตัวด้วย `-c mcp_servers.<ชื่อ>.enabled=false` (ชื่อที่มีขีดไม่ต้องใส่ quote) ดูรายชื่อจาก `codex mcp list`

ถ้าใช้ goal mode ของ codex ให้ใช้บรรทัด **Goal** ที่หัวของแต่ละ BRIEF เป็นเป้าหมาย

## หลัง codex จบทุกครั้ง (ผู้ดูแล)

1. อย่าเชื่อ exit code หรือข้อความ "completed" เปิดดูเอง: `git status`, `git diff`
2. รันเทสตัวจริงบนเครื่อง: `go vet ./... && go test ./...` และเทส frontend
3. เทียบรายงานกับเกณฑ์ผ่านใน BRIEF ทีละข้อ ตัวเลขที่ไม่มีคำสั่งแนบ ถือว่ายังไม่ยืนยัน
4. ทำส่วน "ผู้ดูแลต้องทดสอบ" ใน BRIEF
5. commit แล้วเปิด PR เข้า `develop`

## ห้าม
- ยิง codex หลายตัวพร้อมกันบน working tree เดียว ถ้าจะทำคู่ขนาน ใช้ `git worktree` แยกโฟลเดอร์ต่อ BRIEF
- ให้ codex แก้เอกสาร (`docs/`) พร้อมโค้ดในรอบเดียวกัน
