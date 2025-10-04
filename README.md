# Бот для автоматизации HR-процессов

Этот документ описывает структуру проекта, а также практический функционал представляемый этим ботом.

## Структура проекта

```bash
freelance-platform/
├── 📁 services/
│   ├── 📁 auth-service/
│   ├── 📁 user-service/
│   ├── 📁 project-service/
│   ├── 📁 message-service/
│   ├── 📁 payment-service/
│   ├── 📁 analytics-service/
│   └── 📁 search-service/
├── 📁 shared/
├── 📁 gateway/
├── 📁 infrastructure/
├── 📁 scripts/
├── 📄 docker-compose.yml
├── 📄 docker-compose.prod.yml
├── 📄 Makefile
└── 📄 README.md
```
### 📌 Основной функционал:
```go
// 📝 Создание анкеты
// 📁 internal/transport/vkteams/handler.go
func handleNewOnboardingForm(
    userId string, 
    bot *botgolang.Bot, 
    onboardingService onboardingForm.OnboardingInterface, 
    lei int, 
    department string
) 
```
Назначение:
Создание шаблона анкеты для новых сотрудников

Активация:
Кнопка "Создать анкету для новичков" в интерфейсе бота у hr-сотрудников

⚙️ Логика работы:
1. Валидирует права доступа (только для HR)

2. Генерирует шаблон анкеты с полями:

3. Сохраняет шаблон в БД через onboardingService
```go
// 📥 Сбор данных при помощи анкеты
// 📁 internal/transport/vkteams/handler.go
func handleOnboarding(
    userId string, 
    bot *botgolang.Bot, 
    onboardingService onboardingForm.OnboardingInterface, 
    lei int, 
    department string
)
```
Назначение:
Интерактивное заполнение анкеты сотрудником

Активация:
Автоматически после выбора отдела новым пользователем с ролью "employee"

⚙️ Логика работы:
1. Запускает цепочку вопросов, из созданной hr-ом для этого отдела анкетой
2. Сохраняет ответы в формате JSON
# 🚀 Getting Started

## ⚙️ 1. Настройка окружения

### 🔧 Шаг 1: Конфигурация .env
Замените значения в файле `.env`:
```bash
# 📁 Создайте файл если отсутствует
cp .env.example .env

# 📝 Пример содержимого
DB_URL="postgres://user:password@host:port/dbname?sslmode=disable"
BOT_TOKEN="your_vkteams_bot_token_here"
```
### 🐦 2. Применение миграций
📂 Запуск миграций:
```bash
# Переход в директорию миграций
cd internal/migrations

# Запуск всех непримененных миграций
goose postgres "$DB_URL" up
```
### ▶️ 3. Запуск приложения
🖥️ Старт бота:
```bash
# Из корневой директории проекта
go run cmd/main.go 
```