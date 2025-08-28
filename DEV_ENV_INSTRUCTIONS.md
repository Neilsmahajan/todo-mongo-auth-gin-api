# Instructions to Run the Development Environment

## Setup environment variables

### Create .env

```
cp .env.example .env
```
### Retrieve GOOGLE_KEY and GOOGLE_SECRET by creating a OAuth 2 Client

- Navigate to (Google Cloud Console)[https://console.cloud.google.com/]
- Go to API's & Services > Credentials > Create credentials
- Copy Client ID and Secret to `GOOGLE_KEY` and `GOOGLE_SECRET`

### Make a SESSION_SECRET and copy it to .env

```
openssl rand -base64 32
```

## Start the database

```
make docker-run
```

## Start the server with Air

```
make watch
```

## Login to get a JWT

- Navigate to [http://localhost:8080/auth/google/login](http://localhost:8080/auth/google/login)
- Copy JWT to clipboard

## Curl command examples

After you retrieved your JWT, use the following commands to hit the api routes

### Get your profile information

```
curl -X GET http://localhost:8080/protected/profile \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>" 
```

### Add a task

```
curl -X POST http://localhost:8080/protected/tasks \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
-d '{"description": "A new todo task"}'
```

### Get all tasks
```
curl -X GET http://localhost:8080/protected/tasks \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>"
```

### Get a task by id

```
curl -X GET http://localhost:8080/protected/tasks/<YOUR_TASK_ID> \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>" 
```

### Update a task
```
curl -X PUT http://localhost:8080/protected/tasks/<YOUR_TASK_ID> \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
-d '{"description": "The new and improved task description"}'
```

### Delete a task
```
curl -X DELETE http://localhost:8080/protected/tasks/<YOUR_TASK_ID> \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>"
```

### Complete a task
```
curl -X PUT http://localhost:8080/protected/tasks/<YOUR_TASK_ID>/complete \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>"
```

### Uncomplete a task
```
curl -X PUT http://localhost:8080/protected/tasks/<YOUR_TASK_ID>/uncomplete \
-H "Authorization: Bearer <YOUR_JWT_TOKEN>"
```

## Check users and task collections to see database information

### Connect to database

```
mongosh "mongodb://mongo:mongo@localhost:27017"
```

### Show collections

```
show collections
```

### Show users

```
db.users.find()
```

### Show tasks

```
db.tasks.find()
```


