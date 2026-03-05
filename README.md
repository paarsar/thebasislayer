# The Basis Layer (POC)

A monorepo proof-of-concept demonstrating Plaid integration using a Go backend and an Angular frontend.

## Project Structure

- `basis-be/`: Go backend using the Gin web framework and the official Plaid Go SDK.
- `basis-admin-fe/`: Angular frontend application with a clean, modern UI for linking bank accounts and viewing transactions.

## Tech Stack

- **Backend:** Go, Gin, Viper (config management), Plaid Go SDK.
- **Frontend:** Angular 16, TypeScript, Plaid Link (JS SDK).

## Prerequisites

- [Go](https://go.dev/doc/install) (v1.22+)
- [Node.js & npm](https://nodejs.org/) (Node 20+ recommended)
- [Angular CLI](https://angular.io/cli) (`npm install -g @angular/cli`)
- [Plaid Developer Account](https://dashboard.plaid.com/signup) (for API keys)

## Getting Started

### 1. Backend Setup (`basis-be`)

1. Navigate to the backend directory:
   ```bash
   cd basis-be
   ```
2. Update the `.env` file with your Plaid credentials from the [Plaid Dashboard](https://dashboard.plaid.com/developers/keys):
   ```env
   PLAID_CLIENT_ID=your_client_id
   PLAID_SECRET=your_secret
   PLAID_ENV=sandbox
   PLAID_PRODUCTS=auth,transactions
   PLAID_COUNTRY_CODES=US
   PORT=8080
   ```
3. Run the backend:
   ```bash
   go run main.go
   ```
   The server will start on `http://localhost:8080`.

### 2. Frontend Setup (`basis-admin-fe`)

1. Navigate to the frontend directory:
   ```bash
   cd basis-admin-fe
   ```
2. Install dependencies:
   ```bash
   npm install
   ```
3. Run the frontend:
   ```bash
   npm start
   ```
   The application will be available at `http://localhost:4200`.

## Features

- **Plaid Link Integration:** Seamlessly connect to financial institutions using Plaid's secure Link flow.
- **Transaction Dashboard:** View a list of recent transactions (last 30 days) from the linked account.
- **Sandbox Mode:** Ready to use with Plaid's Sandbox environment for safe testing.

## API Endpoints (Backend)

- `GET /api/create-link-token`: Generates a temporary token to initialize Plaid Link.
- `POST /api/set-access-token`: Exchanges the `public_token` from Link for a permanent `access_token`.
- `GET /api/transactions`: Fetches transaction data for the linked account.
