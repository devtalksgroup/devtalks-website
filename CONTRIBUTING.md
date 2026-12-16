# مشارکت در توسعه

پیش از تغییر، docs/architecture.md و docs/roadmap.md را بخوانید.
برای تغییرات ماژول، Route و Query و تست را کنار ماژول نگه دارید. فایل‌های Go با gofmt قالب‌بندی شوند. وابستگی جدید باید دلیل مشخص داشته باشد. داده شخصی و کلید واقعی به Git اضافه نشود.

```sh
make assets
make generate
go mod tidy
make fmt
go test -race ./...
go vet ./...
```
