# مرحله اول: build
FROM golang:1.23.0-alpine AS builder
# ایمیج سبک Go

WORKDIR /app
# دایرکتوری کاری داخل کانتینر

COPY go.mod go.sum ./
# فقط فایل‌های ماژول

RUN go mod download
# دانلود dependencyها

COPY . .
# کپی کل پروژه

RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/api
# build باینری Go

# ------------------------------

# مرحله دوم: runtime
FROM alpine:latest
# ایمیج خیلی سبک

WORKDIR /app

COPY --from=builder /app/app .
# کپی باینری ساخته شده

EXPOSE 8080
# پورت API

CMD ["./app"]
# اجرای برنامه
