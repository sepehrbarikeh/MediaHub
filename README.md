# 🎬 MediaHub API

<div align="center">

![Go](https://img.shields.io/badge/Go-1.24.2+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-2.52.9-000000?style=for-the-badge&logo=fiber&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791?style=for-the-badge&logo=postgresql&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-1.30.1-000000?style=for-the-badge&logo=go&logoColor=white)
![JWT](https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)

**یک سیستم مدیریت مدیا کامل با احراز هویت JWT و کنترل دسترسی مبتنی بر نقش**

[📚 مستندات API](#-مستندات-api) • [🚀 نصب و راه‌اندازی](#-نصب-و-راهاندازی) • [🔐 امنیت](#-امنیت) • [📋 API Endpoints](#-api-endpoints) • [🏗️ معماری](#️-معماری)

</div>

---

## 📖 فهرست مطالب

- [🎯 ویژگی‌ها](#-ویژگیها)
- [📚 مستندات API](#-مستندات-api)
- [🚀 نصب و راه‌اندازی](#-نصب-و-راهاندازی)
- [🔐 امنیت](#-امنیت)
- [📋 API Endpoints](#-api-endpoints)
- [🏗️ معماری](#️-معماری)
- [🛠️ تکنولوژی‌ها](#️-تکنولوژیها)
- [📁 ساختار پروژه](#-ساختار-پروژه)
- [🧪 تست](#-تست)
- [📝 تغییرات](#-تغییرات)
- [🤝 مشارکت](#-مشارکت)
- [📄 لایسنس](#-لایسنس)

---

## 🎯 ویژگی‌ها

### ✅ **احراز هویت و مجوزدهی**
- **JWT Authentication** با توکن‌های امن
- **Role-Based Access Control (RBAC)** 
- **Permission-based Authorization**
- **Password Hashing** با bcrypt

### 📁 **مدیریت فایل**
- **آپلود فایل** با validation
- **دانلود فایل** امن
- **ویرایش و حذف** فایل‌ها
- **مدیریت metadata** فایل‌ها

### 👥 **مدیریت کاربران**
- **ثبت‌نام و ورود** کاربران
- **مدیریت پروفایل** 
- **سیستم نقش‌ها** (Admin, User)
- **کنترل دسترسی** پیشرفته

### 🛡️ **امنیت پیشرفته**
- **CORS Protection**
- **Input Validation**
- **Error Handling** امن
- **Rate Limiting** (قابل اضافه)

### 📊 **مستندات کامل**
- **Swagger UI** تعاملی
- **API Documentation** کامل
- **Code Comments** فارسی
- **README** جامع

---

## 📚 مستندات API

پس از اجرای سرور، می‌توانید مستندات کامل API را در آدرس زیر مشاهده کنید:

```
http://localhost:4000/swagger/
```

### 🌟 **ویژگی‌های Swagger:**
- ✅ **مستندات کامل** تمام endpoint ها
- ✅ **تست مستقیم API** از طریق UI
- ✅ **نمایش پارامترها** و پاسخ‌ها
- ✅ **احراز هویت JWT** در Swagger
- ✅ **دسته‌بندی endpoint ها** (Authentication, User, Media, Admin)

---

## 🚀 نصب و راه‌اندازی

### پیش‌نیازها

- **Go** 1.24.2 یا بالاتر
- **PostgreSQL** 15 یا بالاتر
- **Git**

### 1️⃣ **کلون کردن پروژه**

```bash
git clone https://github.com/yourusername/mediahub.git
cd mediahub
```

### 2️⃣ **نصب Dependencies**

```bash
go mod tidy
```

### 3️⃣ **تنظیم دیتابیس**

```bash
# ایجاد دیتابیس PostgreSQL
createdb mediahub

# یا با psql
psql -U postgres
CREATE DATABASE mediahub;
```

### 4️⃣ **تنظیم فایل کانفیگ**

فایل `config.yml` را ویرایش کنید:

```yaml
name: "MediaHub"
version: 1.0

server:
  host: "localhost"
  port: 4000

db:
  host: "localhost"
  user: "postgres"
  pass: "your_password"
  name: "mediahub"
  port: 5432

token:
  secretkey: "your_secret_key_here"
  expiretime: 60m
```

### 5️⃣ **اجرای پروژه**

```bash
# Build پروژه
go build -o mediahub main.go

# اجرای سرور
./mediahub
```

### 6️⃣ **تست نصب**

```bash
# تست اتصال به سرور
curl http://localhost:4000/swagger/

# تست API
curl -X POST http://localhost:4000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@example.com","password":"123456"}'
```

---

## 🔐 امنیت

### 🔑 **JWT Authentication**

```go
// تولید توکن
token, err := authService.GenerateJWT(userID)

// اعتبارسنجی توکن
claims, err := authService.ValidateJWT(tokenString)
```

### 👥 **Role-Based Access Control**

| نقش | مجوزها |
|-----|--------|
| **Admin** | تمام مجوزها |
| **User** | `media:create` |

### 🛡️ **مجوزهای امنیتی**

```go
// بررسی مجوز
@Security BearerAuth
@Param permission string "user:list"
```

### 🔒 **Password Security**

```go
// هش کردن پسورد
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// مقایسه پسورد
err := bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
```

---

## 📋 API Endpoints

### 🔓 **Public Routes (بدون نیاز به توکن)**

#### ثبت‌نام کاربر
```http
POST /auth/register
Content-Type: application/json

{
  "name": "نام کاربر",
  "email": "user@example.com", 
  "password": "رمز عبور"
}
```

#### ورود کاربر
```http
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "رمز عبور"
}

# پاسخ موفق
{
  "name": "نام کاربر",
  "email": "user@example.com",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### 🔐 **Protected Routes (نیاز به توکن)**

برای دسترسی به این endpoint ها، توکن JWT را در header ارسال کنید:

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

#### 👤 **مدیریت کاربر**

| متد | Endpoint | توضیح |
|-----|----------|-------|
| `GET` | `/user/profile` | مشاهده پروفایل |
| `PUT` | `/user/update` | ویرایش پروفایل |
| `DELETE` | `/user/delete` | حذف کاربر |

#### 📁 **مدیریت مدیا**

| متد | Endpoint | توضیح |
|-----|----------|-------|
| `POST` | `/media/` | آپلود فایل |
| `GET` | `/media/get-all` | لیست فایل‌ها |
| `PUT` | `/media/:id/update` | ویرایش فایل |
| `DELETE` | `/media/:id/delete` | حذف فایل |
| `GET` | `/media/:id/download` | دانلود فایل |

#### 👨‍💼 **مدیریت ادمین**

| متد | Endpoint | مجوز | توضیح |
|-----|----------|------|-------|
| `GET` | `/admin/` | `user:list` | لیست همه کاربران |
| `GET` | `/admin/:id` | `user:view` | مشاهده کاربر |
| `PUT` | `/admin/:id/update` | `user:update` | ویرایش کاربر |
| `DELETE` | `/admin/:id/delete` | `user:delete` | حذف کاربر |
| `POST` | `/admin/:id/change-role` | `user:role:update` | تغییر نقش |
| `DELETE` | `/admin/media/:id/delete` | `media:delete` | حذف مدیا |
| `PUT` | `/admin/media/:id/update` | `media:update` | ویرایش مدیا |

---

## 🏗️ معماری

### 📐 **Clean Architecture**

```
┌─────────────────────────────────────────────────────────────┐
│                    Presentation Layer                       │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │   Handler   │  │  Middleware  │  │   Router    │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     Business Layer                          │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │ UserService │  │MediaService │  │AdminService │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                    Data Access Layer                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │ Repository  │  │   Database  │  │   Models    │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────┘
```

### 🔄 **Flow Diagram**

```mermaid
graph TD
    A[Client Request] --> B[Middleware]
    B --> C[Authentication]
    C --> D[Authorization]
    D --> E[Handler]
    E --> F[Service]
    F --> G[Repository]
    G --> H[Database]
    H --> G
    G --> F
    F --> E
    E --> I[Response]
```

---

## 🛠️ تکنولوژی‌ها

### 🎯 **Backend Framework**
- **[Fiber](https://gofiber.io/)** - Web framework سریع و انعطاف‌پذیر
- **[GORM](https://gorm.io/)** - ORM برای Go
- **[PostgreSQL](https://www.postgresql.org/)** - دیتابیس رابطه‌ای

### 🔐 **امنیت**
- **[JWT](https://jwt.io/)** - JSON Web Tokens
- **[bcrypt](https://golang.org/x/crypto/bcrypt)** - Password hashing
- **[CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS)** - Cross-Origin Resource Sharing

### 📚 **مستندات**
- **[Swagger](https://swagger.io/)** - API Documentation
- **[Swag](https://github.com/swaggo/swag)** - Swagger generator

### 🧪 **تست و Validation**
- **[ozzo-validation](https://github.com/go-ozzo/ozzo-validation)** - Data validation
- **[Viper](https://github.com/spf13/viper)** - Configuration management

---

## 📁 ساختار پروژه

```
MediaHub/
├── 📁 authentication/
│   └── 🔧 authservice.go      # JWT Authentication
├── 📁 config/
│   └── ⚙️ config.go           # Configuration management
├── 📁 dto/
│   ├── 📄 media.go            # Media DTOs
│   └── 👤 user.go             # User DTOs
├── 📁 pkg/
│   ├── 📁 constant/
│   │   └── 🔧 const.go        # Constants
│   ├── 📁 errs/
│   │   └── ⚠️ customerror.go   # Custom errors
│   └── 📁 seeder/
│       └── 🌱 seeder.go       # Database seeder
├── 📁 repository/
│   ├── 🗄️ db.go              # Database connection
│   ├── 📊 models.go           # Database models
│   ├── 🔄 migrator.go         # Database migrations
│   ├── 👤 user.go             # User repository
│   ├── 📁 media.go            # Media repository
│   └── 👨‍💼 admin.go           # Admin repository
├── 📁 server/
│   ├── 📁 userhandler/
│   │   └── 👤 user.go         # User endpoints
│   ├── 📁 mediahandler/
│   │   └── 📁 media.go        # Media endpoints
│   ├── 📁 adminhandler/
│   │   ├── 👨‍💼 admin.go       # Admin endpoints
│   │   └── 📁 media.go        # Admin media endpoints
│   ├── 📁 middleware/
│   │   ├── 🔐 auth.go         # Authentication middleware
│   │   └── 🛡️ acl.go          # Access control middleware
│   └── 🚀 server.go           # Server setup
├── 📁 service/
│   ├── 📁 userservice/
│   │   └── 👤 userservice.go  # User business logic
│   ├── 📁 mediaservice/
│   │   └── 📁 mediaservice.go # Media business logic
│   └── 📁 adminservice/
│       └── 👨‍💼 adminservice.go # Admin business logic
├── 📁 validator/
│   ├── 📄 filevalidation.go   # File validation
│   └── 👤 uservalidator.go    # User validation
├── 📁 uploads/                # File storage
├── 📁 docs/                   # Swagger documentation
│   ├── 📄 docs.go
│   ├── 📄 swagger.json
│   └── 📄 swagger.yaml
├── ⚙️ config.yml              # Configuration file
├── 📄 go.mod                  # Go modules
├── 📄 go.sum                  # Dependencies checksum
├── 🚀 main.go                 # Application entry point
└── 📖 README.md               # Project documentation
```

---

## 🧪 تست

### 🔧 **تست دستی**

```bash
# تست Swagger UI
curl http://localhost:4000/swagger/

# تست ثبت‌نام
curl -X POST http://localhost:4000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@example.com","password":"123456"}'

# تست ورود
curl -X POST http://localhost:4000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'

# تست آپلود فایل (با توکن)
curl -X POST http://localhost:4000/media/ \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@test.jpg" \
  -F "title=Test File" \
  -F "description=Test Description"
```

### 📊 **تست عملکرد**

```bash
# تست سرعت پاسخ
ab -n 1000 -c 10 http://localhost:4000/swagger/

# تست حافظه
go tool pprof http://localhost:4000/debug/pprof/heap
```

---

## 📝 تغییرات

### 🆕 **نسخه 1.0.0** (2025-08-02)

#### ✅ **اضافه شده**
- سیستم احراز هویت JWT
- مدیریت کاربران و نقش‌ها
- آپلود و مدیریت فایل‌ها
- کنترل دسترسی مبتنی بر نقش
- مستندات Swagger کامل
- Validation و Error handling
- Database seeder

#### 🔧 **بهبود یافته**
- معماری Clean Architecture
- کد تمیز و قابل نگهداری
- امنیت پیشرفته
- مستندات کامل

#### 🐛 **رفع شده**
- مشکلات امنیتی
- خطاهای validation
- مشکلات database connection

---

## 🤝 مشارکت

ما از مشارکت شما استقبال می‌کنیم! لطفاً مراحل زیر را دنبال کنید:

### 📋 **مراحل مشارکت**

1. **Fork کردن پروژه**
   ```bash
   git clone https://github.com/yourusername/mediahub.git
   cd mediahub
   ```

2. **ایجاد branch جدید**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **اعمال تغییرات**
   ```bash
   # کد خود را بنویسید
   go fmt ./...
   go vet ./...
   ```

4. **تست کردن**
   ```bash
   go test ./...
   go build -o mediahub main.go
   ```

5. **Commit کردن**
   ```bash
   git add .
   git commit -m "feat: add your feature description"
   ```

6. **Push کردن**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **ایجاد Pull Request**

### 📋 **راهنمای کدنویسی**

- از **نام‌گذاری فارسی** برای متغیرها استفاده کنید
- **Comment های فارسی** اضافه کنید
- **Error handling** مناسب پیاده‌سازی کنید
- **Tests** برای کد جدید بنویسید
- **Documentation** به‌روزرسانی کنید

---

## 📄 لایسنس

این پروژه تحت لایسنس **MIT** منتشر شده است.

```
MIT License

Copyright (c) 2025 MediaHub

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## 📞 تماس

- **ایمیل**: sepehr.frlncr@gmail.com
- **GitHub**: [@sepehrbarikeh](https://github.com/sepehrbarikeh)
- **وب‌سایت**: [sepehr](https://sepehr-nine.vercel.app/)

---

<div align="center">

**با ❤️ ساخته شده با Go و Fiber**

[⬆️ به بالای صفحه](#-mediahub-api)

</div> 
