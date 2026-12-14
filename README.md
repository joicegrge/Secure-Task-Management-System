# Secure Task Management API

A Go REST API for user registration, login, and task management, with role-based access control (admin and user), built for the Week 7 Authentication & Authorization assessment.

- **Backend:** Go, Gin web framework
- **Database:** MySQL (XAMPP)
- **Authentication:** bcrypt password hashing, JWT (HS256) access tokens with 1-hour expiry
- **Test UI (optional):** Angular app in [frontend](frontend)
- **API testing:** Postman collection in [postman](postman)

## Project layout

```
cmd/server/            Entry point: starts the server and registers routes
internal/auth/         Creates and verifies JWT tokens
internal/database/     Opens the MySQL connection
internal/handlers/     HTTP handlers for auth, tasks, and admin
internal/middleware/   RequireAuth (token check) and RequireRole (role check)
internal/models/       User and Task data structures
internal/store/        Database queries for users and tasks
database/schema.sql    Creates the database and tables
postman/               Postman collection covering the 11 test cases
frontend/              Angular test screen (optional)
```

## Setup

### Requirements
- Go 1.27 or newer (the version in `go.mod`)
- XAMPP (for MySQL)
- Node.js 20 or newer (only for the Angular frontend)

### 1. Start MySQL
1. Open the XAMPP Control Panel and click **Start** next to **MySQL**.
2. Click **Admin** next to MySQL to open phpMyAdmin.
3. Open the **SQL** tab, paste the contents of [database/schema.sql](database/schema.sql), and click **Go**.

This creates the `secure_task_management` database with the `users` and `tasks` tables.

### 2. Configure (optional)
The server connects to `root` with no password on `127.0.0.1:3306`, which is the XAMPP default. To change this, set `DB_DSN`:

```powershell
$env:DB_DSN = "user:password@tcp(127.0.0.1:3306)/secure_task_management?parseTime=true&clientFoundRows=true"
```

For real use, set a strong signing key so tokens cannot be forged:

```powershell
$env:JWT_SECRET = "a-long-random-secret"
```

If `JWT_SECRET` is not set, a local development default is used.

### 3. Run the API
From the project folder:

```powershell
go run ./cmd/server
```

The API listens on `http://localhost:8080`. Check it with `GET /api/health`.

### 4. Run the frontend (optional)
In a second terminal:

```powershell
cd frontend
npm install
npm start
```

Open http://localhost:4200. The dev server forwards `/api` requests to the Go server (see [frontend/proxy.conf.json](frontend/proxy.conf.json)).

## Creating an admin account

Registration always creates a normal user. To create an admin:

1. Register the account through `POST /api/auth/register` or the UI.
2. Run this SQL in phpMyAdmin (or `mysql` on the command line):

```sql
UPDATE secure_task_management.users SET role = 'admin' WHERE email = 'admin@example.com';
```

Log in again to get a token that carries the admin role.

## Roles and access rules

| Role  | Can do |
|-------|--------|
| user  | Create tasks; view, update, and delete only their own tasks; cannot use admin routes |
| admin | Everything a user can do, plus view, update, and delete any task and list all users |

Every access decision is made on the server. The UI only displays what the API returns.

## API reference

All protected endpoints need the header `Authorization: Bearer <token>`.

### Health

| Method | Endpoint | Auth | Response |
|---|---|---|---|
| GET | `/api/health` | No | `200` `{"status": "ok"}` |

### Authentication

| Method | Endpoint | Auth | Request body | Responses |
|---|---|---|---|---|
| POST | `/api/auth/register` | No | `{"name", "email", "password"}` (password min 6 characters) | `201` user object; `400` invalid data or email already registered |
| POST | `/api/auth/login` | No | `{"email", "password"}` | `200` `{"token": "..."}`; `401` invalid email or password |
| GET | `/api/me` | Yes | none | `200` user object; `401` missing/invalid/expired token |

Registration response example:

```json
{
  "id": 1,
  "name": "Asha",
  "email": "asha@test.com",
  "role": "user",
  "createdAt": "2026-12-14T10:00:00Z"
}
```

The password hash is never included in any response.

### Tasks

Task fields: `id`, `title`, `description`, `status` (`Pending`, `In Progress`, or `Completed`), `createdBy`, `createdAt`.

| Method | Endpoint | Auth | Request body | Responses |
|---|---|---|---|---|
| POST | `/api/tasks` | Yes | `{"title", "description", "status"}` (`title` required; `status` defaults to `Pending`) | `201` task; `400` invalid data or status |
| GET | `/api/tasks` | Yes | none | `200` list (admins: all tasks; users: own tasks) |
| GET | `/api/tasks/{id}` | Yes | none | `200` task; `403` not your task; `404` not found |
| PUT | `/api/tasks/{id}` | Yes | `{"title", "description", "status"}` (`status` optional; keeps current value if omitted) | `200` task; `400` invalid data; `403` not your task; `404` not found |
| DELETE | `/api/tasks/{id}` | Yes | none | `200` `{"message": "task deleted"}`; `403`; `404` |

Task response example:

```json
{
  "id": 3,
  "title": "Write report",
  "description": "Chapter 2",
  "status": "Pending",
  "createdBy": 7,
  "createdAt": "2026-12-14T10:05:00Z"
}
```

### Admin

| Method | Endpoint | Auth | Responses |
|---|---|---|---|
| GET | `/api/admin/users` | Admin token | `200` list of users; `403` if not admin |

### Error responses

Errors use one shape:

```json
{ "error": "message" }
```

| Status | Meaning |
|---|---|
| 200 | Success |
| 201 | Created |
| 400 | Invalid request data, duplicate email, or invalid status |
| 401 | Missing, invalid, or expired token; or wrong email/password |
| 403 | Logged in, but not allowed to do this |
| 404 | Resource does not exist |
| 500 | Server or database error |

## Assessment test cases

| # | Test case | How to demonstrate | Expected |
|---|---|---|---|
| 1 | Register a new user | Postman request 1, or the UI register form | 201 |
| 2 | Register with an existing email | Postman request 2 | 400 |
| 3 | Log in with valid credentials | Postman request 3 | 200 with token |
| 4 | Log in with wrong password | Postman request 4 | 401 |
| 5 | Protected endpoint without token | Postman request 5 | 401 |
| 6 | Protected endpoint with invalid/expired token | Postman request 6 | 401 |
| 7 | Create a task as a user | Postman request 7 | 201 |
| 8 | Retrieve own tasks | Postman request 8 | 200 |
| 9 | Another user reads, updates, or deletes a task | Postman requests 9a, 9b, 9c | 403 |
| 10 | Normal user calls admin-only endpoint | Postman request 10 | 403 |
| 11 | Admin manages another user's task | Postman requests 11a, 11b (after making the admin account) | 200 |
| 404 | Request a task that does not exist | Postman request 8b | 404 |

## Postman collection

1. Start the API (`go run ./cmd/server`).
2. In Postman, click **Import** and choose [postman/Secure_Task_Management_API.postman_collection.json](postman/Secure_Task_Management_API.postman_collection.json).
3. Make the admin account for test 11 (see [Creating an admin account](#creating-an-admin-account)). The collection expects `admin@test.com` with password `secret123`. To use a different admin, change the `adminEmail` variable in the collection.
4. Run the requests from top to bottom. Login requests save tokens into collection variables automatically.

**If you run the collection again:** registration of the same email returns 400, which is correct. To start clean, delete the test users in phpMyAdmin or use new emails in the collection variables.

## Frontend testing (Angular UI)

The Angular screen can demonstrate the 11 scenarios in the browser. Start the API and the frontend (see Setup), then open http://localhost:4200 and tick each case once it passes.

- [ ] 1. Register a new user (Register form, new email)
- [ ] 2. Register again with the same email (shows 400)
- [ ] 3. Log in with valid credentials
- [ ] 4. Log in with a wrong password (shows 401)
- [ ] 5. No token: the UI always sends a token after login, so this case is shown with the Postman collection (request 5)
- [ ] 6. Invalid token: in the browser's developer tools, replace the saved `token` value in local storage with `abc.def.ghi`, then reload. The app should log you out, because the server rejects the token
- [ ] 7. Create a task as a normal user
- [ ] 8. The task list shows only your tasks
- [ ] 9. Look up another user's task ID in the look-up box (shows 403)
- [ ] 10. As a normal user, click "Load all users" (shows 403)
- [ ] 11. Log in as an admin, edit another user's task, and save (shows "Task updated.")

## Screenshots

<img width="1600" height="812" alt="image" src="https://github.com/user-attachments/assets/7d99ff36-7a49-47aa-9489-866178f3d367" />

<img width="1600" height="805" alt="image" src="https://github.com/user-attachments/assets/b231f297-10b3-4699-9c65-f135125e967d" />

<img width="1600" height="812" alt="image" src="https://github.com/user-attachments/assets/cf376769-165a-4a9a-b360-af034587e574" />

<img width="1600" height="813" alt="image" src="https://github.com/user-attachments/assets/3005c61e-5081-4797-b6da-6bdb2f9ed9d3" />

<img width="1600" height="814" alt="image" src="https://github.com/user-attachments/assets/2ab8e360-ab55-4407-a1dc-36d1da17e683" />

<img width="1600" height="811" alt="image" src="https://github.com/user-attachments/assets/450a68cb-d3d9-4dd8-ae6d-02fc16927411" />

<img width="1600" height="807" alt="image" src="https://github.com/user-attachments/assets/60c05ffb-235a-45f0-8e8a-3cd1ae5548fa" />

<img width="1600" height="803" alt="image" src="https://github.com/user-attachments/assets/df71d842-6a73-4303-bc0c-e1e833b32b47" />

<img width="1600" height="814" alt="image" src="https://github.com/user-attachments/assets/5380a8af-0766-4bde-901a-8a83a20a0c12" />

<img width="1600" height="817" alt="image" src="https://github.com/user-attachments/assets/c391fb38-9813-4f64-82a8-b23ad6d39abf" />

<img width="1600" height="807" alt="image" src="https://github.com/user-attachments/assets/73d43fc5-8e06-4126-8a3c-156b0f55370f" />

<img width="1600" height="813" alt="image" src="https://github.com/user-attachments/assets/ebafdb9b-4d6f-4c40-8b7f-3d24b77d1244" />


## Notes on security

- Passwords are hashed with bcrypt and never stored or returned in plain text.
- Tokens are signed with HMAC-SHA256 and only the HS256 algorithm is accepted.
- Tokens expire after 1 hour.
- Login errors do not reveal whether an email is registered.
- Ownership and role checks run on the server for every task request.
- Set `JWT_SECRET` to a strong value outside development.
