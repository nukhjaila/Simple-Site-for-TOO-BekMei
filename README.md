# BekMei Training Center — Student & Certificate Management System

A web application for managing employees, courses, and certificates at
**TOO BekMei**, an industrial safety and labor protection training center in
Astana, Kazakhstan.

## Features

- **Employee management** — register, search, edit, and delete employee profiles (name, position, department, contact info)
- **Course management** — maintain the catalog of training programs offered
- **Certificate tracking** — issue certificates with automatic sequential
  numbering, configurable validity period, and live expiry status
  (Valid / Expiring soon / Expired)
- **Printable certificates** — each certificate has its own clean, print-ready page
- **Search** — full-text search across employees and certificates
- **CSV export** — Excel-friendly export (UTF-8 BOM, properly escaped) of all
  certificate records, in the current site language
- **Dashboard** — quick stats, certificate-health ring, and a "needs attention" panel of expiring/expired certificates
- **Russian / English toggle** — every page, label, button, and status badge
  switches language instantly via a cookie-backed toggle in the sidebar and
  topbar. Russian is the default, matching the source company data.

## Seed data

The app ships pre-loaded with BekMei's real HSE training matrix, adapted
from the company's own Excel workbook (`Training_Matrix_ЭКЗ.xlsx`):
**769 employees**, **18 training types** (industrial safety, fire technical
minimum, electrical safety, working at height, first aid, crane/lifting
operations, pressure vessels, LOTO, and more), and **4,191 certificate
records** spanning 2023-2029, each with a real issue date and expiry date
pulled directly from the matrix. Course titles carry both a Russian and an
English name so the catalog switches language along with the rest of the
site. This data lives in `seed_data.json` and is loaded automatically the
first time the app runs (`data/db.json` doesn't exist yet); after that, all
edits persist to `data/db.json` and the bundled seed is no longer touched.

## Tech stack

- **Backend:** Go standard library only (`net/http`'s Go 1.22 method/path
  routing, `html/template`, `encoding/json`, `encoding/csv`)
- **Storage:** a single JSON file (`data/db.json`), guarded by an in-memory
  mutex so concurrent requests can't corrupt it — no external database needed
- **i18n:** a small in-process dictionary (`i18n.go`) keyed by translation
  string, resolved per-request from a `bekmei_lang` cookie — no external
  i18n library
- **Frontend:** plain HTML + CSS, no JavaScript frameworks

## Getting started

```bash
go run .
```

Then open [http://localhost:8080](http://localhost:8080). The app seeds
the real training matrix automatically on first run.

## Project structure

```
bekmei/
├── main.go                  # entry point, routing table
├── models.go                # Student / Course / Certificate structs
├── store.go                 # thread-safe JSON-backed data store + validation
├── seed_data.json           # real BekMei training matrix, embedded at build time
├── viewmodels.go            # display-ready view models (e.g. cert status)
├── stats.go                 # dashboard/topbar statistics aggregation
├── i18n.go                  # RU/EN translation dictionary + language switch
├── render.go                # template loading/rendering helpers
├── handlers_index.go        # dashboard
├── handlers_students.go     # employee CRUD
├── handlers_courses.go      # course CRUD
├── handlers_certificates.go # certificate CRUD, printable view, CSV export
├── go.mod
├── data/
│   └── db.json               # JSON database (auto-created from seed_data.json)
├── templates/
│   ├── layout.html           # shared sidebar / topbar / footer shell
│   ├── index.html            # dashboard
│   ├── students.html / student_form.html / student_view.html
│   ├── courses.html / course_form.html
│   ├── certs.html / cert_form.html / cert_view.html
│   └── 404.html
└── static/
    └── css/style.css
```

## Background

This project was developed as part of an industrial practice internship at
TOO BekMei (June-July 2026). The center previously managed employee
enrollments and certificate records using Excel spreadsheets and paper
forms. This application consolidates those processes into a single
searchable, bilingual web interface, seeded directly from the company's
real training matrix.

---

*Developed by Mukhammed Abu IT_2404 — Computer Science student, Astana IT University*
