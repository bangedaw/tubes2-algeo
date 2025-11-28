# LunarShelf: An e-Library for Everyone
*Tugas Besar 2 — Aljabar Linier dan Geometri (IF2123)*

LunarShelf is a modern digital library platform that combines semantic text search (LSA) and visual cover similarity (PCA) to deliver an intelligent, fast, and intuitive book discovery experience.  
Built with a Go backend and a React + Vite frontend, LunarShelf leverages linear algebra concepts such as SVD, eigen decomposition, PCA, and TF-IDF–based LSA to power its recommendation and search engine.

## 🚀 Project Overview

LunarShelf implements the full specification of the IF2123 Linear Algebra & Geometry final project, including:

### ✔ Features
- Paginated browsing of all books in the dataset  
- Exact title search  
- Keyword search (temporary string-matching; upgraded to LSA in final version)  
- Visual search using PCA on book cover images  
- Semantic similarity search using LSA (SVD-based dimensionality reduction)  
- Book detail page with full content viewer  
- Book recommendation based on reduced semantic vectors  
- Image preprocessing (resize, grayscale, flattening)  
- Text preprocessing (tokenization, stopwords, TF-IDF)

### ✔ Technology Stack
- **Backend**: Go (Gin), custom SVD/PCA/LSA modules  
- **Frontend**: React + TypeScript + Vite, Tailwind v4, ShadCN UI  
- **Deployment**: Docker Compose (frontend + NGINX + backend)  
- **Dataset**: 500+ books (text & cover images) stored under `/data`

---

## 🛠️ How to Run (Development via Docker Compose)

### 1. Requirements
Ensure you have:
- Docker ≥ 20  
- Docker Compose ≥ v2  

### 2. Clone Repository
```bash
git clone https://github.com/IRK-23/algeo2-boelangoesonk.git
cd algeo2-boelangoesonk
```

### 3. Start the Application
This builds and launches both backend & frontend containers:

```bash
docker-compose up --build
```

### 4. Access the App
Frontend:

```
http://localhost:5173 
```
Backend:
```
http://localhost:8080 
```

### 5. Stop Containers
```bash
docker-compose down
```

## 🧱 Project Structure

```
algeo2-boelangoesonk
|-- docs/                      # Final report and documentation
|-- src/
|   |-- backend/               # Go backend (Gin), SVD/PCA/LSA engine
|   |   |-- cmd/
|   |   |   +-- server/        # main.go entrypoint
|   |   |-- internal/
|   |   |   |-- api/           # Routes, handlers, middleware
|   |   |   |   +-- handlers/
|   |   |   +-- books/         # Book repository (mapper.json loader)
|   |   +-- pkg/               # Math & processing libraries
|   |       |-- image/         # PCA, preprocessing for covers
|   |       |-- matrix/        # SVD, eigenvalue, matrix ops
|   |       +-- text/          # Tokenizer, TF-IDF, LSA
|   |
|   +-- frontend/              # React + Vite + Tailwind + ShadCN
|       |-- public/
|       +-- src/
|           |-- assets/
|           |-- components/
|           |   +-- ui/
|           |-- figma/
|           |-- hooks/
|           |-- services/      # API service layer
|           +-- types/         # TypeScript interfaces
|
+-- test/                      # Unit tests, API tests, SVD/LSA tests
```

## 👨‍💻 Authors

| Name | NIM | Role |
|------|------|------|
| **Samuelson Dharmawan Tanuraharja** | *13524001* | UI/UX, Frontend Development, API Implementation |
| **Edward David Rumahorbo** | *13524036* | LSA and Mathematical Logic Implementation |
| **Reinhard Alfonzo Hutabarat** | *13524056* | PCA Implementation, Frontend Development |


## ⭐ Additional Notes

- LunarShelf uses self-implemented SVD, PCA, and LSA as required by the course specification.  
- Preprocessing results are cached under `/data/cache` to significantly speed up startup.  
- Frontend uses Tailwind v4 utilities, custom components via ShadCN, and supports responsive UI.  
- Backend handles dataset loading, preprocessing, embedding calculation, and search endpoints via Gin.
