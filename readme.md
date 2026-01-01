🚀 SymPro
AI-Assisted Systematic Literature Review Platform

SymPro is a full-stack web application that helps researchers perform Systematic Literature Reviews (SLR) using AI-powered study screening.
It combines structured research protocols with Google Gemini AI to provide confident inclusion/exclusion suggestions while keeping the researcher in control.

✨ Highlights

🔐 Secure JWT Authentication

📁 Project-based Literature Management

📄 Study Screening Dashboard

🤖 AI-Assisted Include / Exclude Decisions (Gemini)

🧠 Protocol-Driven Evaluation

✍️ Manual Decision Override

🔒 Encrypted LLM API Key Storage

⚡ Modern UI with Quasar (Vue 3)

🛠 Tech Stack
Frontend

Vue 3

Quasar Framework (Vite)

Vue Router

Axios

Backend

Go (Golang)

Chi Router

MongoDB

JWT Authentication

AI / LLM

Google Gemini (gemini-2.5-flash)

REST API integration

Strict JSON-only responses

🧩 System Architecture
Frontend (Quasar SPA)
        ↓
Backend (Go + Chi REST API)
        ↓
MongoDB
        ↓
Gemini LLM API

🤖 AI Screening Workflow

User creates a project with a review protocol

Studies are uploaded to the project

Backend builds a structured prompt using:

Project protocol

Study title

Study abstract

Gemini evaluates the study

AI returns a strict JSON response:

{
  "suggestion": "include",
  "confidence": 0.92,
  "reasoning": "RCT design matches protocol criteria.",
  "matches": ["Randomized", "Population match"]
}


Result is saved and shown in the dashboard

User can override the decision manually

🔐 Environment Variables

Create a .env file in the backend root:

PORT=8080
MONGO_URI=mongodb://localhost:27017
DB_NAME=sympro
JWT_SECRET=your_jwt_secret
MASTER_KEY=your_encryption_master_key


🔒 MASTER_KEY is used to encrypt/decrypt stored LLM API keys.

▶️ Running the Application
Backend
cd sympro-backend
go mod tidy
go run cmd/server/main.go


Backend runs at:

http://localhost:8080

Frontend
cd sympro-frontend
npm install
quasar dev


Frontend runs at:

http://localhost:9000

🔑 Authentication

JWT-based authentication

Token stored in localStorage

Vue Router guards protect private routes

📂 Backend Folder Structure
internal/
 ├── handlers/      # API endpoints
 ├── llm/           # LLM providers (Gemini, OpenAI, etc.)
 ├── models/        # MongoDB models
 ├── utils/         # Prompt builder, encryption helpers
 └── db/            # Database connection

🎨 Frontend Folder Structure
src/
 ├── pages/         # Login, Dashboard, Upload
 ├── components/    # StudyDetail, Tables
 ├── router/        # Routes & auth guards
 └── boot/          # Axios, app boot files

🔒 Security Design

🔐 LLM API keys are never stored in plain text

🔑 AES encryption using a master key

🛡 All protected routes require a valid JWT

🚧 Planned Enhancements

📊 Bulk study upload (CSV)

👥 Multi-reviewer workflows

📈 Agreement & conflict analysis

📤 Export to PRISMA / CSV / Excel

🧠 Explainability & confidence visualization

👨‍💻 Author

Nithin
Full-Stack Developer | Backend Engineer
Go • Vue • AI Systems • System Design