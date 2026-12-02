# BekMei Training Center — Employee & Certificate Management System

A web application for managing employees, courses and certificates at **TOO BekMei**, an industrial safety and labor protection training center in Astana, Kazakhstan. It replaces an Excel-and-paper workflow with one searchable, bilingual web interface.

Built with the **Go standard library only** — no frameworks and no external database.

## Features

- **Employee management** — register, search, edit and delete employee profiles (name, position, department). Deleting an employee also removes their certificates.
- **Course management** — maintain the catalog of training programs. A course that still has certificates cannot be deleted.
- **Certificate tracking** — issue certificates with automatic sequential numbering (`BM-<year>-<id>`), a configurable validity period and a live expiry status: *Valid*, *Expiring soon* or *Expired*.
- **Printable certificates** — every certificate has its own clean, print-ready page.
- **Search and pagination** — full-text search and paginated lists for employees and certificates.
- **CSV export** — Excel-friendly export (UTF-8 BOM, properly escaped) of all certificate records, in the current site language.
- **Dashboard** — summary counters, a certificate-health ring and a "needs attention" panel of expiring and expired certificates.
- **Russian / English toggle** — every page, label, button and status badge switches language through a cookie-backed toggle. Russian is the default.

## Demo data

The repository ships with an **anonymized demo dataset** so the app is useful on first run:

- **769 employees** with synthetic names, positions and departments;
- **18 training types** (industrial safety, fire technical minimum, electrical safety, working at height, first aid, crane and lifting operations, pressure vessels, LOTO and more), each with a Russian and an English title;
- **4,191 certificate records** with issue and expiry dates between 2023 and 2029.

The structure and volume follow a real training matrix, but the repository contains **no real personal data**. The dataset lives in `data/seed_data.json` and is embedded into the binary at build time. It is loaded automatically the first time the app runs, when `data/db.json` does not exist yet. After that, every change is saved to `data/db.json`, which is created locally and excluded from Git.

## Tech stack

- **Backend:** Go standard library — `net/http` with Go 1.22 method and path routing, `html/template`, `encoding/json`, `encoding/csv`.
- **Storage:** a single JSON file (`data/db.json`) guarded by a `sync.RWMutex`, so concurrent requests cannot corrupt it. Every write goes to a temporary file that is then renamed over the database file.
- **i18n:** a small in-process dictionary (`i18n.go`) resolved per request from a `bekmei_lang` cookie, with no external library.
- **Frontend:** server-rendered HTML and CSS, no JavaScript frameworks.

## Getting started

Requirements: **Go 1.22 or later**.

```bash
go run .
```

Open **http://localhost:8080**. Set the `PORT` environment variable to use another port:

```bash
PORT=9000 go run .
```

To reset the data to the bundled demo dataset, stop the server and delete `data/db.json`.

## Routes

| Method | Path | Description |
| --- | --- | --- |
| GET | `/` | Dashboard |
| GET | `/students`, `/students/new`, `/students/{id}`, `/students/{id}/edit` | List, create form, profile, edit form |
| POST | `/students/new`, `/students/{id}/edit`, `/students/{id}/delete` | Create, update, delete an employee |
| GET | `/courses`, `/courses/new`, `/courses/{id}/edit` | List, create form, edit form |
| POST | `/courses/new`, `/courses/{id}/edit`, `/courses/{id}/delete` | Create, update, delete a course |
| GET | `/certificates`, `/certificates/new`, `/certificates/{id}` | List, issue form, printable certificate |
| GET | `/certificates/export` | CSV export |
| POST | `/certificates/new`, `/certificates/{id}/delete` | Issue, delete a certificate |
| GET | `/lang/{code}` | Switch language (`ru` or `en`) |

## Project structure

```text
bekmei/
├── main.go                  # entry point and routing table
├── models.go                # Student / Course / Certificate structs
├── store.go                 # thread-safe JSON-backed store and validation
├── viewmodels.go            # display-ready view models (e.g. certificate status)
├── stats.go                 # dashboard and topbar statistics
├── pagination.go            # list pagination
├── i18n.go                  # RU/EN dictionary and language switch
├── render.go                # template loading and rendering helpers
├── handlers_index.go        # dashboard
├── handlers_students.go     # employee CRUD
├── handlers_courses.go      # course CRUD
├── handlers_certificates.go # certificate CRUD, printable view, CSV export
├── data/
│   ├── seed_data.json       # anonymized demo dataset, embedded at build time
│   └── db.json              # working database, created on first run (not in Git)
├── templates/               # layout, dashboard, list/form/view pages, 404
├── static/css/style.css
├── go.mod
└── README.md
```

## Limitations

- There is no authentication, so run it only on a trusted network or behind access control.
- The JSON file store suits a single running instance. It is not meant for several instances sharing one file.
- There are no automated tests yet.

## Background

This project was developed during an industrial practice internship at TOO BekMei (June–July 2026). The center previously managed employee enrollments and certificate records with Excel spreadsheets and paper forms.

---

*Developed by Mukhammed Abu — Computer Science student, Astana IT University*