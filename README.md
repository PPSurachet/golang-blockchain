# golang-chant

## สรุปโปรเจกต์

โปรเจกต์นี้คือระบบ API สำหรับจัดการข้อมูลบทสวดมนตร์ โดยเน้นการยืนยันความถูกต้องของไฟล์ PDF ด้วยการทำ hash แล้วบันทึกหลักฐานลง blockchain จำลองในเครื่อง (ไม่ต้องใช้ blockchain จริง) พร้อมเก็บข้อมูลบทสวดแบบใช้งานจริงใน SQLite ผ่าน GORM

### เป้าหมายหลัก

1. เก็บข้อมูลบทสวด (ชื่อ, รายละเอียด, hash PDF, เวลา)
2. ยืนยันไฟล์ PDF ด้วย SHA-256 hash
3. เก็บหลักฐานลง chain จำลองที่ตรวจสอบความต่อเนื่องของ block ได้
4. เปิด API สำหรับอ่านข้อมูลบทสวดและดู proof จาก chain

### เทคโนโลยีที่ใช้

1. Golang สำหรับ API server
2. SQLite สำหรับฐานข้อมูลหลัก
3. GORM สำหรับ ORM และจัดการ persistence
4. Local JSON file สำหรับ blockchain จำลอง

### การทำงานแบบ end-to-end

1. Client อัปโหลด PDF พร้อมข้อมูลบทสวด
2. ระบบคำนวณ SHA-256 hash ของไฟล์
3. บันทึกข้อมูลบทสวดลง SQLite
4. สร้าง block ใหม่ใน chain จำลองที่เชื่อมกับ previous hash
5. เวลาค้นหรือเรียกดูข้อมูล ใช้ฐานข้อมูลเป็นหลัก
6. เวลาขอดู proof ระบบดึง record จาก chain เพื่อยืนยันว่าข้อมูลถูกบันทึกจริง

API ตัวอย่างสำหรับเก็บข้อมูลบทสวดมนตร์ โดย hash ไฟล์ PDF แล้ว:

- เก็บข้อมูลบทสวดใน SQLite ผ่าน GORM
- บันทึกหลักฐาน hash ลง blockchain จำลอง (local JSON)

จึงไม่ต้องสมัครใช้งาน blockchain จริง

## Features

- อัปโหลด PDF และคำนวณ SHA-256 hash
- เก็บข้อมูลบทสวดลง SQLite (GORM)
- บันทึก metadata บทสวด + hash ลง blockchain จำลอง
- ดึงรายการบทสวดแบบค้นหาและแบ่งหน้า
- ดึงรายละเอียดบทสวด
- ดึงข้อมูล proof จาก blockchain
- ดูข้อมูล block ทั้งหมด
- แยกโค้ดเป็นชั้น `repository` / `service` / `handler`

## Data files

- `data/chants.db` เก็บข้อมูลบทสวด
- `data/chain.json` เก็บ blockchain จำลอง

## Run

```bash
go run .
```

เซิร์ฟเวอร์เริ่มที่ `http://localhost:8080`

## API

### 1) Health check

ใช้ตรวจว่า API server ยังทำงานปกติ

```http
GET /health
```

Mock response:

```json
{
  "status": "ok"
}
```

### 2) สร้างบทสวดใหม่จาก PDF

ใช้สร้างข้อมูลบทสวดใหม่จากไฟล์ PDF โดยระบบจะคำนวณ SHA-256 และบันทึกทั้งลง SQLite และ blockchain จำลอง

```http
POST /chants
Content-Type: multipart/form-data
```

Form fields:

- `title` (required)
- `description` (optional)
- `pdf` (required, ไฟล์ .pdf)

Mock response (201 Created):

```json
{
  "id": "ch_1776861000000000000",
  "title": "บทสวดพาหุง",
  "description": "บทสวดเพื่อความเป็นสิริมงคล",
  "pdfHash": "b5d3a1692e10c44c7ec6c1cb3b341d8ae4f5fdaabab6c9845b9c88ddbd278771",
  "createdAt": "2026-04-22T06:30:00Z"
}
```

### 3) ดึงรายการบทสวด

ใช้ดึงรายการบทสวดทั้งหมดแบบแบ่งหน้า และสามารถค้นหาจากชื่อบทสวดได้

```http
GET /chants
```

Query params (optional):

- `search` หรือ `q`: ค้นหาชื่อบทสวด (partial match)
- `page` : หน้าปัจจุบัน (default = 1)
- `pageSize` : จำนวนรายการต่อหน้า (default = 10, max = 100)

Mock response:

```json
{
  "items": [
    {
      "id": "ch_1776861000000000000",
      "title": "บทสวดพาหุง",
      "description": "บทสวดเพื่อความเป็นสิริมงคล",
      "pdfHash": "b5d3a1692e10c44c7ec6c1cb3b341d8ae4f5fdaabab6c9845b9c88ddbd278771",
      "createdAt": "2026-04-22T06:30:00Z"
    }
  ],
  "page": 1,
  "pageSize": 10,
  "total": 1,
  "totalPages": 1,
  "search": "พาหุง"
}
```

### 4) ดึงบทสวดตาม ID

ใช้ดึงรายละเอียดบทสวดรายรายการด้วย chant id

```http
GET /chants/{id}
```

Mock response:

```json
{
  "id": "ch_1776861000000000000",
  "title": "บทสวดพาหุง",
  "description": "บทสวดเพื่อความเป็นสิริมงคล",
  "pdfHash": "b5d3a1692e10c44c7ec6c1cb3b341d8ae4f5fdaabab6c9845b9c88ddbd278771",
  "createdAt": "2026-04-22T06:30:00Z"
}
```

### 5) ดึง blockchain proof ของบทสวด

ใช้ดึงหลักฐานว่าบทสวดนี้ถูกบันทึกอยู่ใน block ไหนของ chain พร้อม hash ที่ใช้ตรวจสอบ

```http
GET /chants/{id}/proof
```

Mock response:

```json
{
  "chant": {
    "id": "ch_1776861000000000000",
    "title": "บทสวดพาหุง",
    "description": "บทสวดเพื่อความเป็นสิริมงคล",
    "pdfHash": "b5d3a1692e10c44c7ec6c1cb3b341d8ae4f5fdaabab6c9845b9c88ddbd278771",
    "createdAt": "2026-04-22T06:30:00Z"
  },
  "blockIndex": 5,
  "blockHash": "4c354ec5d4dd4f64259ff4f4a24540b5cf378812df9b89ca3df486e6ee224988",
  "previousHash": "d357f4f95f4f230a8dbf708c4e8ac8d0e6b5355f7b08d3a71f9f2b5f6f8a2e44",
  "recordedAt": "2026-04-22T06:30:00Z",
  "merkleLikeRef": "d203fb5f87939e9cf545255f8fb913f6344dcf6a9ec38e740f1ec6f1d8a6d8ce"
}
```

### วิธีตรวจสอบว่า proof ถูกต้อง

การเช็คว่า proof ถูกต้อง ให้ตรวจ 3 ชั้นนี้:

1. ข้อมูลไฟล์ต้องตรงกับ hash ที่บันทึก
- นำไฟล์ PDF ต้นฉบับมาคำนวณ SHA-256 ใหม่
- ค่าที่ได้ต้องตรงกับ `chant.pdfHash` และ `pdfHash` ใน record ของ block

2. block ต้องไม่ถูกแก้ไข
- นำข้อมูล block (`index`, `timestamp`, `previousHash`, `records`) มาคำนวณ hash ใหม่
- ค่าที่ได้ต้องตรงกับ `blockHash` ใน proof

3. chain ต้องต่อเนื่อง
- ตรวจทุก block ว่า `current.previousHash == previous.hash`
- ตรวจตั้งแต่ genesis จนถึง block ที่มี chant นี้
- ถ้าข้อใดไม่ผ่าน แปลว่าข้อมูลถูกแก้หรือ chain เสีย

สรุปสั้น: proof จะเชื่อถือได้เมื่อ ไฟล์ตรง hash + block hash ตรวจผ่าน + ความต่อเนื่องของ chain ถูกต้อง

ข้อจำกัดของโปรเจกต์นี้:

- เป็น blockchain จำลองในเครื่องเดียว ไม่มี consensus จากหลาย node
- จึงเหมาะกับการตรวจสอบเชิงโครงสร้าง/ระบบภายใน มากกว่าการยืนยันแบบ public blockchain จริง

### 6) ดึง block ทั้งหมด

ใช้ดึง block ทั้งหมดจาก blockchain จำลองเพื่อตรวจสอบประวัติการบันทึก

```http
GET /blocks
```

Mock response:

```json
[
  {
    "index": 0,
    "timestamp": "2026-04-22T05:00:00Z",
    "previousHash": "0",
    "hash": "e8f4c8d4b77a2875ad71063f5d39b2ce5f2f462a604f8f0db4fc2b6a4c7fe7e6",
    "records": []
  },
  {
    "index": 1,
    "timestamp": "2026-04-22T06:30:00Z",
    "previousHash": "e8f4c8d4b77a2875ad71063f5d39b2ce5f2f462a604f8f0db4fc2b6a4c7fe7e6",
    "hash": "4c354ec5d4dd4f64259ff4f4a24540b5cf378812df9b89ca3df486e6ee224988",
    "records": [
      {
        "chantId": "ch_1776861000000000000",
        "title": "บทสวดพาหุง",
        "pdfHash": "b5d3a1692e10c44c7ec6c1cb3b341d8ae4f5fdaabab6c9845b9c88ddbd278771",
        "description": "บทสวดเพื่อความเป็นสิริมงคล",
        "createdAt": "2026-04-22T06:30:00Z"
      }
    ]
  }
]
```

หมายเหตุ: ค่า `id`, `hash`, `timestamp` ในตัวอย่างเป็น mock เพื่ออธิบายรูปแบบข้อมูลจริง

## ตัวอย่าง curl

```bash
curl -X POST http://localhost:8080/chants \
  -F "title=บทสวดพาหุง" \
  -F "description=บทสวดเพื่อความเป็นสิริมงคล" \
  -F "pdf=@./sample/chant.pdf"

curl http://localhost:8080/chants
curl "http://localhost:8080/chants?search=พาหุง&page=1&pageSize=5"
curl http://localhost:8080/chants/ch_1710000000000000000
curl http://localhost:8080/chants/ch_1710000000000000000/proof
curl http://localhost:8080/blocks
```

## Project structure

- `main.go` bootstrap server
- `handler.go` HTTP layer + request validation
- `service.go` business logic (hash + db + blockchain orchestration)
- `repository.go` data access (GORM + SQLite)
- `chain_store.go` simulated blockchain persistence and validation
- `models.go` shared models/response types
