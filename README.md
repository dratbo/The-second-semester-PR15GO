<h1 align="center"> Привет! Я <a target="_blank"> Кармеев Артур из группы ЭФМО-01-25 </a> 
<img src="https://github.com/blackcater/blackcater/raw/main/images/Hi.gif" height="32"/></h1>
<h3 align="center"> Данная практика была самой интересной :crown: </h3>

<h3 align="center"> Практическая работа №15: Деплой приложения на VPS. Настройка systemd </h3>


Структура работы:
    
    └── pz15-VPS/
        ├── .gitignore
        ├── go.mod
        ├── README.md
        ├── deploy/
        │   ├── tasks.env.example
        │   └── tasks.service.example
        ├── bin/
        │   └── tasks
        ├── .git/
        ├── internal/
        │   ├── task/
        │   │   ├── model.go
        │   │   └── repo.go
        │   ├── service/
        │   │   └── task_service.go
        │   ├── httpapi/
        │   │   ├── handler.go
        │   │   └── version.go
        │   └── config/
        │       └── config.go
        └── cmd/
            └── tasks/
                └── main.go


## 1. VPS

<table cellpadding="10">
  <tr>
    <td><img width="974" height="516" alt="image" src="https://github.com/user-attachments/assets/23b8a39a-f976-44b9-bd25-8e88106cfc6d" /></td>
  </tr>
</table>

<table cellpadding="10">
  <tr>
    <td><img width="974" height="521" alt="image" src="https://github.com/user-attachments/assets/f8bade8d-8417-4855-a284-e4c34e202518" /></td>
  </tr>
</table>



## 2. Создание отдельного пользователя для сервиса


<table cellpadding="10">
  <tr>
    <td><img width="974" height="521" alt="image" src="https://github.com/user-attachments/assets/bf19f1ae-57c6-4a28-a22c-eb3227caf09e" /></td>
  </tr>
</table>

<table cellpadding="10">
  <tr>
    <td><img width="974" height="523" alt="image" src="https://github.com/user-attachments/assets/1c9ab77d-c261-4fa2-a78d-608e70851574" /></td>
  </tr>
</table>


## 3. Перекидываем бинарник


<table cellpadding="10">
  <tr>
    <td><img width="974" height="520" alt="image" src="https://github.com/user-attachments/assets/81db14bd-13e5-45ff-9c31-c9707f488f7e" /></td>
  </tr>
</table>


## 4. Перемещаем бинарник в рабочую директорию


<table cellpadding="10">
  <tr>
    <td><img width="974" height="524" alt="image" src="https://github.com/user-attachments/assets/6b2b63e4-556d-496d-8a21-94d1f1cfc47d" /></td>
  </tr>
</table>


## 5. Создаём unit-файл systemd


<table cellpadding="10">
  <tr>
    <td><img width="974" height="520" alt="image" src="https://github.com/user-attachments/assets/9216a5a8-e65a-4012-a6ac-f05c7c805aed" /></td>
  </tr>
</table>


## 6. Перечитываем конфигурацию systemd


<table cellpadding="10">
  <tr>
    <td><img width="974" height="525" alt="image" src="https://github.com/user-attachments/assets/eafb7238-5519-4094-b410-340904052ec4" /></td>
  </tr>
</table>


## 7. Запускаем сервис


<table cellpadding="10">
  <tr>
    <td><img width="974" height="528" alt="image" src="https://github.com/user-attachments/assets/b96bb6cd-2078-4771-8f71-cfa35ba2deb1" /></td>
  </tr>
</table>


## 8. Включаем автозапуск


<table cellpadding="10">
  <tr>
    <td><img width="974" height="521" alt="image" src="https://github.com/user-attachments/assets/31d987df-bab0-4a7b-b2a6-acb0a51d572e" /></td>
  </tr>
</table>


## 9. Проверим статус сервиса


<table cellpadding="10">
  <tr>
    <td><img width="974" height="526" alt="image" src="https://github.com/user-attachments/assets/4e1d899b-ae2f-42ac-baf3-13daa9f2e434" /></td>
  </tr>
</table>


## 10. Посмотрим логи через journalctl


<table cellpadding="10">
  <tr>
    <td><img width="974" height="526" alt="image" src="https://github.com/user-attachments/assets/2392fbea-33ad-491f-92b9-1bea6d2e5bf6" /></td>
  </tr>
</table>


## 11. Проверим доступность приложения

Проверка на VPS

<table cellpadding="10">
  <tr>
    <td><img width="974" height="524" alt="image" src="https://github.com/user-attachments/assets/68c507ac-21b6-4a0d-acfd-4b199e91c1dd" /></td>
  </tr>
</table>

Проверка на локальном устройстве:)

<table cellpadding="10">
  <tr>
    <td><img width="974" height="515" alt="image" src="https://github.com/user-attachments/assets/466661e9-0a31-4086-a58c-eb638233ae09" /></td>
  </tr>
</table>


## 12. Зафиксировали базовые команды управления сервисом

Для управления службой используются следующие команды:
- Запуск:
```
sudo systemctl start tasks
```
- Остановка:
```
sudo systemctl stop tasks
```
- Перезапуск:
```  
sudo systemctl restart tasks
```
- Проверка статуса:
```  
sudo systemctl status tasks
```
- Отключение автозапуска:
```  
sudo systemctl disable tasks
```

Остановка

<table cellpadding="10">
  <tr>
    <td><img width="974" height="521" alt="image" src="https://github.com/user-attachments/assets/2a196714-a5b6-4f61-b2aa-2a6c88b472b6" /></td>
  </tr>
</table>

Рестарт

<table cellpadding="10">
  <tr>
    <td><img width="974" height="523" alt="image" src="https://github.com/user-attachments/assets/ae82d310-1d8f-4bee-881a-64ff589968ad" /></td>
  </tr>
</table>

Отключать автозапуск не буду :rage:


## 13. Выполним обновление версии приложения

### Изменение минимальное: в ответ /health добавлено поле version

<table cellpadding="10">
  <tr>
    <td><img width="974" height="522" alt="image" src="https://github.com/user-attachments/assets/97c785a5-1cdd-4974-a12c-ff8176e6e946" /></td>
  </tr>
</table>

<table cellpadding="10">
  <tr>
    <td><img width="974" height="526" alt="image" src="https://github.com/user-attachments/assets/238dd55e-0009-4c9a-ac39-7c37029b8a5b" /></td>
  </tr>
</table>



## 14. Выполним откат при неудачном обновлении


<table cellpadding="10">
  <tr>
    <td><img width="974" height="521" alt="image" src="https://github.com/user-attachments/assets/f3d4a5b7-209a-43c2-a5f2-77d839798d1e" /></td>
  </tr>
</table>


## 15. Зафиксируем замечание по портам и безопасности

Открывать наружу следует только те порты, которые действительно нужны. В реальной эксплуатации часто используется схема:
- приложение слушает локальный адрес, например 127.0.0.1:8082;
- снаружи работает NGINX на 80/443;
- NGINX проксирует запросы к приложению.
В учебной работе допускается прямое открытие порта приложения, но вы должны понимать, что в промышленной практике чаще используется reverse proxy.


## Контрольные вопросы :broken_heart:

**1. Что такое VPS и зачем он нужен backend-разработчику?**

VPS (Virtual Private Server) — виртуальный сервер в сети. Backend-разработчику он нужен, чтобы разместить сервис в интернете, обеспечить постоянную работу приложения и отделить среду разработки от эксплуатации.

**2. Почему запуск приложения на VPS отличается от локального запуска на компьютере разработчика?**

На VPS сервис должен работать постоянно, без привязки к IDE и SSH-сессии. Нужны отдельный пользователь, конфигурация через env, systemd для автозапуска и перезапуска, просмотр логов через journalctl. Локально достаточно go run в терминале.

**3. Для чего используется systemd?**

systemd управляет службами в Linux: автозапуск при старте сервера, перезапуск при падении, статус сервиса, логи. Превращает приложение из «процесса в терминале» в управляемую системную службу.

**4. Почему не рекомендуется запускать серверное приложение от root?**

При ошибке или взломе приложение получит полные права на сервер. Отдельный пользователь (tasksuser) ограничивает ущерб и соответствует практике least privilege.

**5. Зачем выносить конфигурацию в отдельный env-файл?**

Можно менять порт, адреса сервисов и уровень логов без перекомпиляции. Секреты не попадают в репозиторий. Один бинарник — разные конфиги для dev и prod.

**6. Что делает параметр Restart=always?**

systemd автоматически перезапускает сервис, если он аварийно завершился. Пауза перед рестартом задаётся RestartSec.

**7. Для чего нужен EnvironmentFile в unit-файле?**

Подключает внешний файл конфигурации (например /etc/tasks/tasks.env) и передаёт переменные окружения процессу при запуске.

**8. Как проверить состояние службы через systemctl?**

```
sudo systemctl status tasks
```

Показывает, активна ли служба, последние строки лога и код выхода.

**9. Как посмотреть логи сервиса через journalctl?**

Последние записи:
```
sudo journalctl -u tasks --no-pager -n 100
```

В реальном времени:
```
sudo journalctl -u tasks -f
```

**10. Что нужно сделать перед обновлением unit-файла systemd?**

Отредактировать файл в /etc/systemd/system/tasks.service, затем выполнить:
```
sudo systemctl daemon-reload
```
Без daemon-reload systemd не подхватит изменения.

**11. Почему полезно иметь процедуру отката версии?**

Если новый бинарник не запускается, можно быстро вернуть tasks.old и восстановить работу без долгой отладки на проде.

**12. Зачем в реальных системах часто используют NGINX перед приложением?**

NGINX принимает HTTP/HTTPS снаружи, может раздавать статику, балансировать нагрузку, терминировать SSL и проксировать запросы на backend (tasks на localhost:8082). Приложение не торчит напрямую в интернет.
