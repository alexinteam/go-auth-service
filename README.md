# User Profile Service

Сервис управления пользователями и профилями с аутентификацией на основе JWT токенов.

## Установка и запуск

cp env.example .env

### Команды

- `./user-profile-service server` - запуск HTTP сервера
- `./user-profile-service migrate` - выполнение миграций базы данных

### Установка в Kubernetes

#### Ручное развертывание

```bash
# все будет развернуто в NS user-profile

kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/redis.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secrets.yaml
kubectl wait --for=condition=ready pod -l app=postgres -n user-profile --timeout=300s
kubectl wait --for=condition=ready pod -l app=redis -n user-profile --timeout=300s
kubectl apply -f k8s/migrate-job.yaml
kubectl wait --for=condition=complete job/user-profile-migrate -n user-profile --timeout=300s
kubectl apply -f k8s/app.yaml
```

####  Очистка

```bash
kubectl delete -f k8s/app.yaml
kubectl delete -f k8s/migrate-job.yaml
kubectl delete -f k8s/secrets.yaml
kubectl delete -f k8s/configmap.yaml
kubectl delete -f k8s/namespace.yaml
```

## API Endpoints

### Аутентификация

- `POST /api/v1/auth/register` - Регистрация пользователя
- `POST /api/v1/auth/login` - Вход в систему
- `POST /api/v1/auth/refresh` - Обновление токена
- `POST /api/v1/auth/logout` - Выход из системы

### Профиль

для получения данных нужно использовать Bearer token с данными из login

- `GET /api/v1/profile` - Получение профиля (требует аутентификации)
- `PUT /api/v1/profile` - Обновление профиля (требует аутентификации)

### Health Check

- `GET /health` - Проверка состояния сервиса

## Тестирование

### Запуск тестов с Newman

1. Установите Newman:
```bash
npm install -g newman
```

2. Запустите коллекцию тестов:
```bash
newman run postman/User\ Profile\ Service.postman_collection.json \
  --reporters cli,json \
  --reporter-json-export results.json
```