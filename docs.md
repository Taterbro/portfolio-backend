# Portfolio Backend API

Base URL: `/api`

All responses use a common envelope:

```json
{ "success": true, "data": { ... } }
```

Errors:

```json
{ "success": false, "message": "...", "error": { "field": "reason" } }
```

## Authentication

Routes marked **protected** require a Bearer token:

```
Authorization: Bearer <token>
```

### Google OAuth

| Method | Route                      | Description                                              |
| ------ | -------------------------- | -------------------------------------------------------- |
| GET    | `/auth/login`              | Starts the Google OAuth flow (redirects to Google).      |
| GET    | `/auth/google/callback`    | OAuth callback. Returns `{ "token": "<jwt>" }` on success. The Google email must already exist in the `accounts` table. |

## Static files

Uploaded files are served from `/uploads/*` (e.g. `/api/uploads/<filename>`).

---

## Experience

| Method | Route                          | Auth      | Description                                  |
| ------ | ------------------------------ | --------- | -------------------------------------------- |
| GET    | `/experience`                  | public    | List all experience entries.                 |
| GET    | `/experience/:id`              | public    | Get a single experience entry.               |
| POST   | `/experience`                  | protected | Create an experience entry.                  |
| PUT    | `/experience/:id/tags`         | protected | Replace all tags.                            |
| DELETE | `/experience/:id/tags/:tag`    | protected | Remove a single tag.                         |
| PUT    | `/experience/:id`              | protected | Partially update an experience entry.        |

### POST `/experience`

```json
{
  "date": "2024-01-15T00:00:00Z",
  "frontendDate": "Jan 2024",
  "companyName": "Acme Corp",
  "role": "Software Engineer",
  "tags": ["go", "backend"],
  "description": "Built the thing. At least 10 characters.",
  "companyWebsite": "https://acme.com"
}
```

`date` is required and must be a valid UTC date string (RFC 3339). `companyWebsite` is optional but must be a valid URL. `tags` is optional.

### PUT `/experience/:id`

Same fields as POST, but all optional. Only provided fields are updated; missing fields keep their current values.

### PUT `/experience/:id/tags`

```json
{ "tags": ["go", "postgres"] }
```

### DELETE `/experience/:id/tags/:tag`

Removes `:tag` from the entry's tags. Returns 404 if the tag is not present.

---

## Projects

| Method | Route            | Auth      | Description                                    |
| ------ | ---------------- | --------- | ---------------------------------------------- |
| GET    | `/projects/all`  | public    | List all projects, newest `projectDate` first. |
| POST   | `/projects/all`  | protected | Create a project.                              |
| PUT    | `/projects/all/:id` | protected | Partially update a project.                 |
| DELETE | `/projects/all/:id` | protected | Delete a project.                           |

### POST `/projects/all`

```json
{
  "projectName": "Portfolio",
  "projectYear": 2026,
  "projectDate": "2026-08-05T00:00:00Z",
  "projectLink": "https://example.com",
  "projectLinkText": "View project"
}
```

`projectName`, `projectYear`, `projectDate` (RFC 3339), and `projectLink` (valid URL) are required. `projectLinkText` is optional.

### PUT `/projects/all/:id`

Same fields as POST, but all optional. Only provided fields are updated; missing fields keep their current values.

---

## Featured projects

| Method | Route                          | Auth      | Description                         |
| ------ | ------------------------------ | --------- | ----------------------------------- |
| GET    | `/projects/featured`           | public    | List all featured projects.         |
| POST   | `/projects/featured`           | protected | Create a featured project.          |
| PUT    | `/projects/featured/:id`       | protected | Partially update a featured project. |
| PUT    | `/projects/featured/:id/tags`  | protected | Replace all tags.                   |
| DELETE | `/projects/featured/:id`       | protected | Delete a featured project.          |

### POST `/projects/featured` (multipart/form-data)

| Field         | Type       | Required | Notes                          |
| ------------- | ---------- | -------- | ------------------------------ |
| `name`        | text       | yes      | 2–100 characters               |
| `description` | text       | yes      | at least 10 characters         |
| `thumbnail`   | file       | yes      | uploaded, stored in `/uploads` |
| `liveUrl`     | text       | no       | must be a valid URL            |
| `githubUrl`   | text       | no       | must be a valid URL            |
| `tags`        | text       | no       | repeat the field for multiple  |

### PUT `/projects/featured/:id` (multipart/form-data)

Same fields as POST, but all optional. Empty fields keep their current values. If a new `thumbnail` file is provided it replaces the existing one (the old file is removed).

| Field         | Type   | Notes                         |
| ------------- | ------ | ----------------------------- |
| `name`        | text   | 2–100 characters              |
| `description` | text   | at least 10 characters        |
| `thumbnail`   | file   | replaces the existing file    |
| `liveUrl`     | text   | must be a valid URL           |
| `githubUrl`   | text   | must be a valid URL           |
| `tags`        | text   | repeat the field for multiple |

### PUT `/projects/featured/:id/tags`

```json
{ "tags": ["go", "react"] }
```

---

## Journals

| Method | Route             | Auth      | Description                                  |
| ------ | ----------------- | --------- | -------------------------------------------- |
| GET    | `/journals`       | public    | List all journals, newest `createdAt` first. |
| POST   | `/journals`       | protected | Create a journal.                            |
| PUT    | `/journals/:id`   | protected | Partially update a journal.                  |
| PUT    | `/journals/:id/tags` | protected | Replace all tags.                         |
| DELETE | `/journals/:id`   | protected | Delete a journal.                            |

### POST `/journals` (multipart/form-data)

| Field   | Type   | Required | Notes                                    |
| ------- | ------ | -------- | ---------------------------------------- |
| `title` | text   | yes      | 2–200 characters                        |
| `body`  | text   | yes      | 10–1000 characters                      |
| `mood`  | text   | yes      | at most 10 characters                   |
| `tags`  | text   | no       | repeat the field for multiple           |
| `media` | file   | no       | if multiple files are sent, only the first is used; stored in `/uploads` |

### PUT `/journals/:id`

Same form fields as POST, but all optional. Empty fields keep their current values. If a new `media` file is provided it replaces the existing one (the old file is removed).

### PUT `/journals/:id/tags`

```json
{ "tags": ["personal", "travel"] }
```

---

## Notes

- `:id` params are UUIDs for projects and journals; experience ids are strings.
- `tags` arrays in JSON bodies: send `"tags": ["a", "b"]`.
- `tags` in multipart forms: send repeated `tags=a&tags=b` fields.
