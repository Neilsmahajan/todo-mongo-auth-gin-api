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

## Get your profile information

```
curl -X GET http://localhost:8080/protected/profile \
-H "Authorization: Bearer <your_jwt_token>" 
```

## Add a task

```
curl -X POST http://localhost:8080/protected/tasks \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <your_jwt_token>" \
-d '{"description": "A new todo task"}'
```

## Get all tasks
```
curl -X GET http://localhost:8080/protected/tasks \
-H "Authorization: Bearer <your_jwt_token>"
```

## Get a task by id

```
curl -X GET http://localhost:8080/protected/tasks/{id} \
-H "Authorization: Bearer <your_jwt_token>" 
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
