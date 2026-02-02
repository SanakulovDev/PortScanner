# 🚀 Go High-Performance Port Scanner

Go (Golang) tilida yozilgan, yuqori tezlikda ishlovchi, parallel (concurrent) **Port Scanner**. 
Ushbu vosita tarmoq xavfsizligini o'rganish, ochiq portlarni aniqlash va xizmatlar versiyasini (Banner Grabbing) ko'rish uchun mo'ljallangan.

---

## ⚡ Xususiyatlari

* **Concurrency (Parallelizm):** Go Routines va Channels yordamida bir vaqtning o'zida minglab portlarni tekshiradi.
* **Worker Pool Pattern:** Kompyuter resurslarini (CPU/RAM) ortiqcha zo'riqtirmaslik uchun "Ishchilar hovuzi" usulidan foydalanilgan.
* **Smart Timeout:** "Firewall Drop" (filtrangan) portlarda qotib qolmaslik uchun qisqa vaqt (Timeout) qo'yilgan.
* **Banner Grabbing:** Ochiq portdagi xizmat turini va versiyasini aniqlaydi (masalan: `SSH-2.0-OpenSSH`, `Apache/2.4`).
* **HTTP/HTTPS Detection:** 80 va 8080 portlar uchun maxsus HTTP so'rov yuborib, server versiyasini aniqlaydi.
* **Sorted Output:** Natijalar tartibsiz (asinxron) topilsa ham, ekranga portlar tartibi bo'yicha chiroyli chiqadi.

---

## 🛠 Texnologiyalar

Loyiha quyidagi Go konsepsiyalari asosida qurilgan:
- **`net` package:** TCP/IP ulanishlar uchun.
- **`sync.WaitGroup`:** Goroutinelarni boshqarish uchun.
- **`Channels`:** Ma'lumotlarni xavfsiz almashish uchun (Pipeline).
- **`sync/atomic`:** Xavfsiz hisoblagichlar uchun (Stress test rejimida).

---

## 🚀 O'rnatish va Ishlatish

### 1. Talablar
Kompyuteringizda [Go (Golang)](https://go.dev/dl/) o'rnatilgan bo'lishi kerak.

### 2. Loyihani yuklab olish
```bash
git clone [https://github.com/username/port-scanner.git](https://github.com/username/port-scanner.git)
cd port-scanner