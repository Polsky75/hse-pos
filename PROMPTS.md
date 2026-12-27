# Журнал промтов — ПОС

## 2026-12-27 — ДЗ-2 «ПОС»

> @/Users/polsky/Downloads/КПО-ДЗ-2-ПОС.pdfНеобходимо сделать домашнее задание, реализовав сервис "ПОС". Стоит использовать архитектуру Clean, порождающие, структурные и поведенческие паттерны. Все паттерны при этом должны быть уместны. Стоит реализовать только ядро - как и говорится в задании. Результат требуется сохранить в папке @/Users/polsky/go/, чтобы я лучше контролировал процесс разработки

**Сделано:** создан проект `~/go/hse-pos` с ядром ПОС: доменная модель DDD (Student, Rubric, Criterion, Evaluation, value objects, EvaluationFactory, GradingService, FinalScoreService), Clean Architecture (domain → application → infrastructure/presentation, DI-контейнер в `internal/container`), паттерны Factory, Decorator и Strategy, JSON-хранение и CSV-экспорт, консольное меню и demo-сценарий, тесты инвариантов и сценариев, README.

---

## 2026-12-27 — Первый коммит и GitHub

> Нужен первый коммит и репозиторий на GitHub

**Сделано:** инициализирован git-репозиторий (ветка `main`), создан первый коммит; репозиторий: https://github.com/Polsky75/hse-pos.
