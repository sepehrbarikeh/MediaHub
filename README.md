# MediaHub API

این پروژه یک API برای مدیریت کاربران با سیستم احراز هویت JWT است.

## توابع مربوط به توکن

### 1. تولید توکن (GenerateJWT)
- **مکان**: `authentication/authservice.go`
- **تابع**: `GenerateJWT(userID int64) (string, error)`
- **استفاده**: در سرویس لاگین برای تولید توکن JWT

### 2. اعتبارسنجی توکن (ValidateJWT)
- **مکان**: `authentication/authservice.go`
- **تابع**: `ValidateJWT(tokenString string) (*Claims, error)`
- **استفاده**: در middleware برای اعتبارسنجی توکن‌های ارسالی

## API Endpoints

### Public Routes (بدون نیاز به توکن)

#### 1. ثبت‌نام کاربر
```http
POST /user/register
Content-Type: application/json

{
  "name": "نام کاربر",
  "email": "user@example.com",
  "password": "رمز عبور"
}
```

#### 2. ورود کاربر
```http
POST /user/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "رمز عبور"
}
```

**پاسخ موفق**:
```json
{
  "name": "نام کاربر",
  "email": "user@example.com",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Protected Routes (نیاز به توکن)

برای دسترسی به این endpoint ها، باید توکن JWT را در header ارسال کنید:

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

#### 3. مشاهده پروفایل
```http
GET /user/profile
Authorization: Bearer <token>
```

#### 4. به‌روزرسانی پروفایل
```http
PUT /user/update
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "نام جدید",
  "email": "newemail@example.com"
}
```

#### 5. حذف کاربر
```http
DELETE /user/delete
Authorization: Bearer <token>
```

## نحوه کارکرد سیستم توکن

### 1. در سرویس لاگین:
- کاربر اطلاعات ورود را ارسال می‌کند
- سیستم پس از تایید، توکن JWT تولید می‌کند
- توکن در پاسخ برگردانده می‌شود

### 2. در هندلر پروفایل:
- middleware توکن را از header استخراج می‌کند
- توکن اعتبارسنجی می‌شود
- اطلاعات کاربر از توکن استخراج می‌شود
- userID در context قرار می‌گیرد
- هندلر از userID برای دریافت اطلاعات پروفایل استفاده می‌کند

## ساختار فایل‌ها

```
MediaHub/
├── authentication/
│   └── authservice.go      # توابع تولید و اعتبارسنجی توکن
├── server/
│   ├── handler/
│   │   └── user.go         # هندلرهای API
│   └── middleware/
│       └── auth.go         # middleware احراز هویت
├── service/
│   └── userservice.go      # سرویس‌های کاربر
└── config.yml              # تنظیمات توکن
```

## تنظیمات توکن

در فایل `config.yml`:

```yaml
token:
  secretkey: "secret_key"    # کلید رمزنگاری توکن
  expiretime: 60m           # زمان انقضای توکن
```

## نکات امنیتی

1. **کلید رمزنگاری**: از کلید قوی و پیچیده استفاده کنید
2. **زمان انقضا**: توکن‌ها باید زمان انقضای مناسب داشته باشند
3. **HTTPS**: در محیط تولید حتماً از HTTPS استفاده کنید
4. **ذخیره‌سازی**: توکن‌ها را در سمت کلاینت به صورت امن ذخیره کنید 