# tasks-api
## Запуск
```
cd cmd/server/
```
```
go run main.go
```
## Эндпоинты
`GET /tasks` `Получение списка задач`
### Параметры
```
None
```
### Ответы
<table>
  <thead>
    <tr>
      <th>http code</th>
      <th>content type</th>
      <th>response</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>200</td>
      <td>application/json</td>
      <td>{"status_code":200,"data":[{"id":1,"title":"Learn Go","done":false}]}</td>
    </tr>
  </tbody>
</table>

### Примеры cURL
```
curl -X GET http://localhost:8080/tasks
```
`POST /tasks` `Создание задачи`
### Параметры
<table>
  <thead>
    <tr>
      <th>name</th>
      <th>example value</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>body</td>
      <td>{"title":"Learn Go","done":true}</td>
    </tr>
  </tbody>
</table>

### Ответы
<table>
  <thead>
    <tr>
      <th>http code</th>
      <th>content type</th>
      <th>response</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>201</td>
      <td>application/json</td>
      <td>{"status_code":201,"data":{"id":3,"title":"Finish packing","done":false}}</td>
    </tr>
    <tr>
      <td>400</td>
      <td>application/json</td>
      <td>{"status_code":400,"data":"Название задачи обязательно"}</td>
    </tr>
        <tr>
      <td>415</td>
      <td>application/json</td>
      <td>{"status_code":415,"data":"Требуется Content-Type: application/json"}</td>
    </tr>
  </tbody>
</table>

### Примеры cURL
```
curl -X POST -H "Content-Type: application/json" -d '{"Title": "Finish packing","Done": false}' http://localhost:8080/tasks
```

`GET /tasks/{id}` `Получение информации по задаче`
### Параметры
```
None
```
### Ответы
<table>
  <thead>
    <tr>
      <th>http code</th>
      <th>content type</th>
      <th>response</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>200</td>
      <td>application/json</td>
      <td>{"status_code":200,"data":{"id":2,"title":"Wash the dishes","done":true}}</td>
    </tr>
    <tr>
      <td>400</td>
      <td>application/json</td>
      <td>{"status_code":400,"data":"Некорректный ID"}</td>
    </tr>
        <tr>
      <td>404</td>
      <td>application/json</td>
      <td>{"status_code":404,"data":"Задача не найдена"}</td>
    </tr>
  </tbody>
</table>

### Примеры cURL
```
curl -X GET http://localhost:8080/tasks/2
```

`PUT /tasks/{id}` `Редактирование задачи`
### Параметры
<table>
  <thead>
    <tr>
      <th>name</th>
      <th>example value</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>body</td>
      <td>{"Done": true}</td>
    </tr>
  </tbody>
</table>

### Ответы
<table>
  <thead>
    <tr>
      <th>http code</th>
      <th>content type</th>
      <th>response</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>200</td>
      <td>application/json</td>
      <td>{"status_code":200,"data":{"id":1,"title":"Learn Go","done":true}}</td>
    </tr>
    <tr>
      <td>400</td>
      <td>application/json</td>
      <td>{"status_code":400,"data":"Некорректный ID"}</td>
    </tr>
        <tr>
      <td>404</td>
      <td>application/json</td>
      <td>{"status_code":404,"data":"Task with id 3 not found"}</td>
    </tr>
        <tr>
      <td>415</td>
      <td>application/json</td>
      <td>{"status_code":415,"data":"Требуется Content-Type: application/json"}</td>
    </tr>
  </tbody>
</table>

### Примеры cURL
```
curl -X PUT -H "Content-Type: application/json" -d '{"Done": true}' http://localhost:8080/tasks/1
```

`DELETE /tasks/{id}` `Удаление задачи`
### Параметры
```
None
```
### Ответы
<table>
  <thead>
    <tr>
      <th>http code</th>
      <th>content type</th>
      <th>response</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>200</td>
      <td>application/json</td>
      <td>{"status_code":200,"data":"Задача 1 удалена"}</td>
    </tr>
    <tr>
      <td>400</td>
      <td>application/json</td>
      <td>{"status_code":400,"data":"Некорректный ID"}</td>
    </tr>
        <tr>
      <td>404</td>
      <td>application/json</td>
      <td>{"status_code":404,"data":"Задача не найдена"}</td>
    </tr>
  </tbody>
</table>

### Примеры cURL
```
curl -X DELETE -H "Content-Type: application/json" http://localhost:8080/tasks/1
```