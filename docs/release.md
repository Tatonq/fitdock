# fitdock: แผน versioning, build หลายระบบ และการทดสอบ

สถานะ (4 ธ.ค. 2026): `.github/workflows/ci.yml` และ `release.yml` สร้างแล้ว ไฟล์จริงอาจต่างจากร่างในข้อ 5 ให้ถือไฟล์ใน `.github/workflows/` เป็นหลัก · `ci.yml` ผ่านบน `develop` ครบทั้ง test, Windows, Ubuntu 22.04 และ 24.04 · `release.yml` ยังไม่เคยรัน · ยังไม่ได้ตั้ง branch protection และ default branch ตอนนี้ยังเป็น `develop`

---

## 1. Versioning

### รูปแบบเลขเวอร์ชัน
ใช้ [Semantic Versioning](https://semver.org): `MAJOR.MINOR.PATCH`

| เปลี่ยนตรงไหน | เมื่อไหร่ | ตัวอย่าง |
|---|---|---|
| PATCH | แก้บั๊ก ไม่เพิ่มความสามารถ | `0.3.1` → `0.3.2` |
| MINOR | เพิ่มเมนูหรือความสามารถใหม่ | `0.3.2` → `0.4.0` |
| MAJOR | เปลี่ยนแบบที่ผู้ใช้ต้องทำอะไรเพิ่ม เช่น ย้ายที่เก็บข้อมูล | `1.4.0` → `2.0.0` |

- **ก่อนออก 1.0** ใช้ `0.x.y` ระหว่างนี้ MINOR เปลี่ยนแบบไม่เข้ากันกับของเดิมได้
- **ออก 1.0.0** เมื่อผ่านขั้น 1–6 ในสเปกครบ และทดสอบบน Windows จริงแล้ว

### รุ่นทดสอบ (pre-release)

| ช่อง | รูปแบบ tag | ใครใช้ |
|---|---|---|
| alpha | `v0.4.0-alpha.1` | ตัวเองทดสอบ ยังไม่ครบ |
| beta | `v0.4.0-beta.1` | เพื่อนนักวิ่งที่ยอมลองของใหม่ |
| rc | `v0.4.0-rc.1` | ตัวที่จะออกจริงถ้าไม่เจอปัญหา |
| stable | `v0.4.0` | ทุกคน |

บน GitHub Releases ตั้ง alpha / beta / rc เป็น "pre-release" เสมอ

### เลขเวอร์ชันมาจากที่เดียว: git tag
- ไม่เขียนเลขเวอร์ชันลงไฟล์ด้วยมือ
- ตอน build ฉีดเลขจาก tag เข้า Go ด้วย `-ldflags`
  ```
  -X main.version=0.4.0-beta.1 -X main.commit=<sha> -X main.date=<build date>
  ```
- Windows ต้องการเลขไฟล์เป็นตัวเลขล้วน จึงตัด pre-release ออกก่อนใส่ `wails.json` (`info.productVersion` = `0.4.0`)
- build ที่ไม่มี tag แสดงเวอร์ชันเป็น `0.0.0-dev+<sha>`
- โปรแกรมแสดงเวอร์ชันในหน้าตั้งค่า และพิมพ์ด้วย `fitdock --version`

### ข้อความ commit และ CHANGELOG
- เขียน commit แบบ [Conventional Commits](https://www.conventionalcommits.org): `feat:`, `fix:`, `perf:`, `docs:`, `chore:`
  - `feat` = เพิ่ม MINOR, `fix` = เพิ่ม PATCH, มี `!` หรือ `BREAKING CHANGE:` = เพิ่ม MAJOR
- สร้าง `CHANGELOG.md` จาก commit ด้วย [git-cliff](https://git-cliff.org) ตอนออก release
- ใส่ CHANGELOG ช่วงนั้นเป็นข้อความของ GitHub Release

### เวอร์ชันฐานข้อมูล
- ตาราง `meta.schema_version` เป็นตัวเลขนับขึ้นทีละ 1 แยกจากเวอร์ชันโปรแกรม
- ทุกครั้งที่เปลี่ยนโครงฐานข้อมูล เพิ่มไฟล์ migration ใหม่ ห้ามแก้ migration เดิม
- โปรแกรมเวอร์ชันใหม่ต้องเปิดฐานข้อมูลของเวอร์ชันเก่าได้ (ทดสอบในข้อ 4.4)
- ถ้าเจอฐานข้อมูลที่ใหม่กว่าโปรแกรม (ผู้ใช้ลดเวอร์ชัน) ให้แจ้งเตือนและไม่เขียนทับ

---

## 2. Build หลายระบบ

### สิ่งที่ออกในแต่ละ release

| ไฟล์ | ระบบ | หมายเหตุ |
|---|---|---|
| `fitdock-<ver>-windows-amd64-setup.exe` | Windows 10 / 11 | ตัวติดตั้ง NSIS ติดตั้ง WebView2 ให้ถ้ายังไม่มี |
| `fitdock-<ver>-windows-amd64-portable.zip` | Windows 10 / 11 | ไม่ต้องติดตั้ง แตกไฟล์แล้วเปิด |
| `fitdock_<ver>_amd64-ubuntu24.04.deb` | Ubuntu 24.04+ | ใช้ webkit2gtk-4.1 |
| `fitdock_<ver>_amd64-ubuntu22.04.deb` | Ubuntu 22.04 | ใช้ webkit2gtk-4.0 |
| `SHA256SUMS.txt` | ทุกระบบ | ค่า checksum ของทุกไฟล์ |

**ยังไม่ทำ:** AppImage (รวม WebKitGTK เข้าไปให้ทำงานทุก distro ยาก ทำทีหลังถ้ามีคนขอ), macOS, Windows ARM64

### Build ที่ไหน
- **ใช้เครื่องของระบบนั้นจริงใน GitHub Actions** (Windows build บน Windows, Ubuntu build บน Ubuntu แต่ละเวอร์ชัน) เพื่อให้ทดสอบตัวติดตั้งได้ในเครื่องเดียวกัน
- **บนเครื่องพัฒนา** build ข้ามเป็น Windows จาก Ubuntu ได้ (`wails build -platform windows/amd64 -nsis`) ใช้ตอนพัฒนาเท่านั้น ตัวที่ปล่อยจริงมาจาก CI เสมอ
- โค้ดต้องไม่ใช้ cgo ยกเว้นที่ Wails ใช้เองบน Linux เพื่อให้ build ข้าม Windows ได้ (SQLite ใช้ `modernc.org/sqlite`, WPD ใช้ `go-ole` ซึ่งเป็น pure Go)

### ทำ .deb
- ใช้ [nFPM](https://nfpm.goreleaser.com) จากไฟล์ `build/linux/nfpm.yaml`
- ระบุ dependency: `libwebkit2gtk-4.1-0` (24.04) หรือ `libwebkit2gtk-4.0-37` (22.04), `libgtk-3-0`
- ติดตั้งไฟล์ `.desktop` และไอคอน เพื่อให้ขึ้นในเมนูโปรแกรม

### Code signing (Windows)
- เวอร์ชันแรกไม่เซ็น ผู้ใช้จะเห็น SmartScreen ต้องกด "More info" → "Run anyway" (เขียนไว้ใน README แล้ว)
- ถ้าแจกกว้างขึ้น ค่อยซื้อใบรับรองแล้วเพิ่มขั้นเซ็นใน workflow ก่อนสร้าง checksum

---

## 3. Branch และ flow การออก release

### Branch

| branch | ใช้ทำอะไร | ออกเวอร์ชันแบบไหน | merge เข้าจาก |
|---|---|---|---|
| `feature/*`, `fix/*` | งานแต่ละชิ้น | ไม่ออก | แตกจาก `develop` |
| `develop` | รวมงานที่เสร็จแล้ว | ไม่ออก (CI build ทุก PR) | `feature/*`, `fix/*` |
| `test` | ทดสอบรวม รวมถึงเสียบนาฬิกาจริง | `-alpha.N` | `develop` |
| `staging` | ตัวที่เกือบออกจริง ให้คนนอกลอง | `-beta.N`, `-rc.N` | `test` |
| `master` | ตัวที่ออกจริง | stable `vX.Y.Z` | `staging` |
| `hotfix/*` | แก้บั๊กด่วนของตัวที่ออกแล้ว | PATCH | แตกจาก `master` แล้ว merge กลับทั้ง `master` และ `develop` |

```
feature/* ─PR─▶ develop ─PR─▶ test ─PR─▶ staging ─PR─▶ master
                  │             │           │            │
               CI build     tag alpha   tag beta/rc   tag stable
```

- `develop`, `test`, `staging`, `master` ตั้งเป็น protected branch บน GitHub ห้าม push ตรง ต้องผ่าน PR และ CI
- tag เวอร์ชันบน branch ตามตารางเท่านั้น เช่น tag stable จาก `master` เท่านั้น
- `master` คือ default branch ของ repo

### ขั้นตอนออก release
1. merge ขึ้นไปจนถึง branch ของช่องที่จะออก (เช่น `staging` สำหรับ beta)
2. อัปเดต `CHANGELOG.md` (git-cliff) แล้ว tag
   ```bash
   git tag -a v0.4.0-beta.1 -m "v0.4.0-beta.1"
   git push origin v0.4.0-beta.1
   ```
3. workflow `release.yml` build ทุกระบบ ทดสอบติดตั้ง แล้วสร้าง **draft** release พร้อมไฟล์และ checksum
4. ทำ checklist ด้วยมือ (ข้อ 4.5) บนเครื่องจริง
5. กด publish

ไม่ publish อัตโนมัติ เพราะการทดสอบกับนาฬิกาจริงทำใน CI ไม่ได้

**ที่วางไฟล์ให้ดาวน์โหลด:** ยังไม่ได้ตัดสินใจ จะทำ URL ดาวน์โหลดแยกภายหลัง ตอนนี้ร่างไว้เป็น GitHub Releases

---

## 4. การทดสอบ

### 4.1 Unit test (Go) ทุก PR
- `go vet ./...` และ `go test ./...` บน Ubuntu
- `GOOS=windows go vet ./...` เพื่อให้แน่ใจว่าโค้ด Windows (`wpd_windows.go`) คอมไพล์ได้ แม้รันบน Linux
- **ไฟล์ตัวอย่าง (fixtures):** ไฟล์ .fit จริงใน `testdata/`
  - **ต้องลบพิกัด GPS ออกก่อน commit** เพราะไฟล์จริงบอกตำแหน่งบ้านและเส้นทางวิ่ง ทำสคริปต์ `scripts/strip-gps` ไว้
  - `.gitignore` บล็อกไฟล์ `.fit` ทุกไฟล์ไว้แล้ว ถ้าจะ commit ไฟล์ตัวอย่างต้องเพิ่มข้อยกเว้นเฉพาะไฟล์ที่ลบพิกัดแล้วเป็นรายไฟล์ ห้ามเปิดทั้งโฟลเดอร์
  - เลือกไฟล์ที่ครอบคลุม: รัน interval ที่มี workout (2 ธ.ค.), รันเบาที่มีหยุด (29 พ.ย.), รันไม่มี workout, ไฟล์เสีย / ตัดกลาง
- **Golden test** ค่าที่รู้คำตอบแล้ว:

| ไฟล์ | ต้องได้ |
|---|---|
| รัน 2 ธ.ค. | lap งานหลัก 5:50, 5:53, 5:35 ต่อกม. · ขั้น workout `Rep 1360s 155-170bpm` · ป้าย "พักไม่ลง" |
| รัน 29 พ.ย. | ป้าย "หยุด X ครั้ง" (X > 0) · ระยะ 16.26 กม. |
| ไฟล์ตัดกลาง | ไม่ crash แจ้งว่าไฟล์เสีย |
| นำเข้าไฟล์เดิมซ้ำ | จำนวนรันไม่เพิ่ม |

### 4.2 Frontend ทุก PR
- `npm run typecheck`, `npm run lint`, `npm test` (Vitest) ใน `frontend/`
- ทดสอบฟังก์ชันแปลงค่า (pace, เวลา, หน่วย) และ component ที่มีเงื่อนไข เช่น ป้ายเตือน

### 4.3 Build test ทุก PR (3 ระบบ)
แต่ละระบบใน matrix ต้องผ่าน:
1. `wails build` สำเร็จ
2. `fitdock --version` พิมพ์เวอร์ชันได้
3. `fitdock --selftest testdata/` ถอดไฟล์ตัวอย่างและเช็กค่า golden **โดยไม่เปิดหน้าต่าง** (ต้องเช็ก flag นี้ก่อนเริ่ม Wails เพื่อให้รันใน CI ได้โดยไม่มีจอ)

### 4.4 Release test (ตอน tag)
นอกจาก 4.1–4.3 แล้ว ในแต่ละระบบ:

| ระบบ | ทดสอบ |
|---|---|
| Windows | ติดตั้งเงียบ `setup.exe /S` → เช็กไฟล์อยู่ใน Program Files → รัน `--version` และ `--selftest` → ถอนการติดตั้งเงียบ → เช็กว่าลบหมด |
| Windows portable | แตก zip → รัน `--version` |
| Ubuntu 22.04 / 24.04 | `sudo apt install ./fitdock_*.deb` → รัน `--version` และ `--selftest` → `sudo apt remove fitdock` |
| ทุกระบบ | **ทดสอบอัปเกรด:** ใช้ฐานข้อมูลตัวอย่างจากเวอร์ชันก่อน (`testdata/db/v<N>.db`) เปิดด้วยเวอร์ชันใหม่ ข้อมูลต้องครบ |
| ทุกระบบ | **ขนาดไฟล์:** ตัวติดตั้ง Windows ไม่เกิน 20 MB ถ้าเกินให้ CI fail |

### 4.5 Checklist ด้วยมือก่อน publish
ทดสอบใน CI ไม่ได้ ต้องทำกับเครื่องและนาฬิกาจริง

- [ ] Windows 11: ติดตั้ง → เสียบ Forerunner 265 → ดึงรันใหม่ได้ครบ
- [ ] Windows 10: ติดตั้งบนเครื่องที่ไม่มี WebView2 → ตัวติดตั้งลงให้เอง → เปิดได้
- [ ] Windows: เปิด Garmin Express ค้างไว้ → fitdock ขึ้นข้อความให้ปิด
- [ ] Ubuntu 24.04: เสียบนาฬิกา → ดึงรันใหม่ได้ครบ
- [ ] อัปเกรดจากเวอร์ชันก่อนบนเครื่องจริง ข้อมูลและ RPE ที่กรอกไว้ยังอยู่
- [ ] RAM ขณะเปิดรายการ 100 รัน ไม่เกิน 150 MB (จดค่าลงใน release note)
- [ ] เปิดโปรแกรมจนเห็นหน้าแรกภายใน 2 วินาที (จดค่า)

---

## 5. ร่าง GitHub Actions

### `.github/workflows/ci.yml`

```yaml
name: ci
on:
  pull_request:
  push:
    branches: [develop, test, staging, master]

jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version-file: go.mod }
      - uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: npm
          cache-dependency-path: frontend/package-lock.json
      - run: sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev
      - run: go vet ./... && go test ./...
      - run: GOOS=windows go vet ./...
      - working-directory: frontend
        run: npm ci && npm run typecheck && npm run lint && npm test -- --run

  build:
    needs: test
    strategy:
      fail-fast: false
      matrix:
        include:
          - { os: windows-latest, tags: "",          exe: build/bin/fitdock.exe }
          - { os: ubuntu-22.04,   tags: "",          exe: build/bin/fitdock }
          - { os: ubuntu-24.04,   tags: webkit2_41,  exe: build/bin/fitdock }
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version-file: go.mod }
      - uses: actions/setup-node@v4
        with: { node-version: 22 }
      - if: matrix.os == 'ubuntu-22.04'
        run: sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev
      - if: matrix.os == 'ubuntu-24.04'
        run: sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev
      - run: go install github.com/wailsapp/wails/v2/cmd/wails@latest
      - run: wails build -tags "${{ matrix.tags }}"
        shell: bash
      - run: ${{ matrix.exe }} --version && ${{ matrix.exe }} --selftest testdata
        shell: bash
```

### `.github/workflows/release.yml` (โครง)

```yaml
name: release
on:
  push:
    tags: ["v*"]

jobs:
  build:
    # matrix เดียวกับ ci.yml
    # 1. VERSION=${GITHUB_REF_NAME#v} และ FILEVER=${VERSION%%-*}
    # 2. ใส่ FILEVER ลง wails.json (info.productVersion) ด้วย jq
    # 3. wails build -ldflags "-X main.version=$VERSION -X main.commit=$GITHUB_SHA -X main.date=<date>"
    #    Windows เพิ่ม -nsis
    # 4. ทำ zip portable (Windows) / .deb ด้วย nfpm (Ubuntu)
    # 5. smoke test ตามข้อ 4.4
    # 6. upload-artifact

  publish:
    needs: build
    runs-on: ubuntu-24.04
    permissions: { contents: write }
    steps:
      # download-artifact ทั้งหมด → สร้าง SHA256SUMS.txt
      # gh release create "$GITHUB_REF_NAME" --draft --notes-file <changelog ช่วงนี้>
      #   เพิ่ม --prerelease ถ้า tag มี "-"
```

ตอนสร้างจริง ให้ตรวจเวอร์ชันล่าสุดของ action แต่ละตัว และปักเวอร์ชันของ Wails CLI ให้ตรงกับใน `go.mod` แทน `@latest`

---

## 6. อัปเดตโปรแกรม (ทำทีหลัง)
- เวอร์ชันแรกไม่มีอัปเดตอัตโนมัติ ผู้ใช้โหลดตัวใหม่จาก GitHub Releases เอง
- ถ้าทำ ให้เป็นแบบ **ถามก่อน**: เช็ก GitHub Releases API ว่ามีเวอร์ชันใหม่ไหม ขึ้นปุ่มให้ไปโหลด ปิดได้ในตั้งค่า เพื่อไม่ให้โปรแกรมเชื่อมเน็ตโดยผู้ใช้ไม่รู้
