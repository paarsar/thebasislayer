# Specification: The Basis Layer (Multi-Tenant Rewards Platform)

## 1. Overview
The Basis Layer is a multi-tenant financial data platform for merchant loyalty. It serves two primary administrative tiers: **Basis Operations** (platform owners) and **Merchant Administration** (retailers). The platform automates the ingestion of customer financial data via Plaid to power custom reward campaigns, providing deep insights into consumer behavior and campaign performance.

### Target Users
- **Basis Operations (Super-Admin):** Platform owners responsible for onboarding, managing, and monitoring Merchant organizations.
- **Merchant Admin:** Individual retail organizations (e.g., "Coffee Co", "Global Mart") managing their own reward ecosystem.
- **Financial Analysts:** Evaluating aggregate performance and financial liability across the platform.

---

## 2. User Personas

- **The Customer (End User):** A regular shopper at a Merchant (e.g., "Global Mart"). Their goal is to earn rewards automatically by linking their existing bank cards, without needing a new physical loyalty card.
- **Merchant Admin:** A manager at the retail organization. Their goal is to drive customer loyalty by creating high-ROI reward policies while carefully monitoring financial exposure and accrual.
- **Basis Operations (Platform Admin):** The system owner. Their goal is to onboard new Merchants and ensure the global platform (API, Webhooks, Data Ingestion) is healthy and secure.

---

## 3. Core User Flow: The Reward Lifecycle

This story tracks the journey of a single transaction from a Customer's swipe to a Merchant's dashboard.

1. **Card Linking:** The Customer uses the Merchant's app (powered by Plaid Link) to connect their primary spending account. This establishes a secure, persistent connection for transaction monitoring.
2. **Transaction Ingestion:** The Customer makes a purchase. Plaid sends a `SYNC_UPDATES_AVAILABLE` webhook to the Basis Backend, which immediately fetches the new transaction.
3. **Merchant Canonicalization (Spade):** The raw Plaid merchant string (e.g., `TGT-78923-MINNEAPOLIS`) is passed to the **Spade** integration. Spade returns a clean, canonical merchant record (`Target`), ensuring the transaction is accurately mapped to the correct Merchant organization.
4. **Policy Evaluation:** The Reward Engine evaluates the transaction against active Merchant policies (e.g., *"Earn 5% back at Partner A and B"*).
5. **Cap Enforcement:** The engine checks the Customer's current monthly accrual. If a policy has a $50 monthly cap and the user has already earned $48, this transaction only triggers a $2 reward.
6. **Immutable Ledgering:** A permanent, immutable entry is created in the `Awards` ledger, linking the specific `TransactionID` to the `PolicyID` and the final `AwardAmount`.
7. **Admin Reporting:** The Merchant Admin console updates in real-time. The "Exposure" (total potential liability) and "Accrual" (actual rewards earned) metrics reflect the new transaction.

---

## 4. Architecture

### 4.1 Multi-Tenant Backend (Go)
- **Architecture:** **Three-Layered Design**
    - **Controllers:** Handle HTTP routing (via `RegisterRoutes`), request binding, and response envelope formatting.
    - **Services:** Contain the core business logic. All services are instantiated via a centralized `services.InitializeServices` function to manage dependency injection.
    - **DAO (Data Access Object):** Direct interaction with GORM and SQLite. Repositories are managed within the `repository` package.
- **Middleware & Security:**
    - **JWT Authentication:** A mandatory middleware for protected routes that validates a JWT provided in the `x-auth-id` request header.
    - **Exclusion List:** A configurable list of `{Method, Path}` patterns (supporting wildcards like `*`) that are exempt from JWT validation (e.g., `POST /v1/auth/*`).
    - **Identity Injection:** Upon successful validation, the middleware extracts the `userId` and `userType` and injects an `APIUser` struct into the Gin context, making it accessible to all downstream controllers and services.
- **Application Bootstrapping:**
    - **`App` Struct:** Encapsulates the entire application state (DB, Repos, Services, Controllers, and the Gin Engine).
    - **Responsibility:** Handles middleware configuration (CORS, Logging), route registration, and server lifecycle management, allowing `main.go` to be a minimal entry point.
- **Routing Module:**
    - **Location:** `controllers/` package.
    - **Responsibility:** Defines all API versioning, route groups, and maps endpoints to specific controller methods, keeping `main.go` lean.
- **Configuration Management:**
    - **Environment-based:** Sensitive credentials, database paths, and service-level toggles are managed exclusively via an `.env` file (and never committed to source control).
    - **Viper:** Utilized to bind environment variables to a structured configuration object.
- **Database Module:**
    - **Package:** `database/` (Decoupled from `main.go`).
    - **Responsibility:** Manages the lifecycle of the GORM connection and performs `AutoMigrate` for schema consistency.
- **Database Abstraction:** 
    - **Interface-Driven Design:** The backend will communicate with the persistence layer through an interface (e.g., `Repository` or `DBInterface`). 
    - **Portability:** This allows for a clean transition from **SQLite** to **PostgreSQL** or other engines in the future without modifying the Service or Controller layers.
- **ORM:** **GORM** (using `AutoMigrate` for automatic schema, index, and constraint generation).
- **Database:** **SQLite** (Initial implementation for local development and POC).
- **Plaid Integration:** Official Plaid Go SDK for transaction ingestion.
- **Tenant Isolation:** Data is logically partitioned by `MerchantID` to ensure strict privacy between organizations.
- **Role:** Handles platform-level onboarding, merchant-specific Plaid configurations, and execution of reward logic.

### 4.2 Unified Admin Dashboard (Angular)
- **Framework:** **Angular 17**
- **Theme:** Based on the **SB Admin 2** Bootstrap template.
- **Dynamic Branding Strategy (Nginx-led):**
    - **Detection:** Nginx identifies the merchant via the subdomain (e.g., `schnuck.thebasislayer.com`).
    - **Injection:** Nginx uses the `sub_filter` module to replace a placeholder meta tag in `index.html` with the detected slug:
      `<meta name="merchant-slug" content="basis-default">` -> `<meta name="merchant-slug" content="schnuck">`
    - **Hydration:** On startup, the Angular app reads this meta tag and fetches the corresponding branding configuration (colors, logos) from a public backend endpoint.
- **Branding Cache (Nginx):**
    - **Caching:** Branding JSON is cached at the Nginx edge for 60 minutes to minimize backend load.
    - **Eviction:** Programmatic eviction is triggered by the `BrandingService` when a merchant's configuration is updated. This is achieved via a `proxy_cache_bypass` directive triggered by a secure internal header.
- **Role:** **Dynamic Admin Interface**. The UI adapts based on user permissions:
  - **Basis View:** Onboarding portal for new Merchants and global platform health. Includes a "Merchants" menu item that lists all merchants, and a dashboard card for quick access. This view provides the ability to add new merchants, edit existing merchant details, view a unified "Merchant Details" page, and create associated `MERCHANT_ADMIN` users.
  - **Merchant View:** Specialized dashboard for managing the loyalty lifecycle. Includes a "Settings" view mapping to the unified "Merchant Details" page for self-service organization overview.
- **BrandingService (Basis Ops Only):**
  - Specialized service within the Admin Dashboard for managing global merchant branding.
  - Controls the colors, logos, and UI assets for all tenants.
  - Triggers the Nginx cache purge upon successful configuration updates.

---

## 5. Merchant Admin Capabilities

The Merchant Admin interface is centered around the management and monitoring of reward campaigns:

- **Create Policy:** Define the rules, triggers, and formulas for reward distribution (e.g., "$1 spend = 1 point").
- **View Exposure:** Monitor the total potential financial liability and aggregate rewards currently held by customers.
- **Monitor Accrual:** Real-time tracking of reward events as transactions are processed and matched to policies.
- **Pause Campaign:** Ability to instantly suspend or resume active reward campaigns to manage budget or operational issues.

---

## 6. Backend Platform Responsibilities

The backend platform is the core engine that powers both the Basis Ops and Merchant Admin interfaces, as well as the merchant-facing APIs. Its primary responsibilities include:

### 6.1 Merchant API & Integration Management
- **API Key Management:** Issuing, revoking, and managing the security of API keys for each merchant.
- **Merchant API:** Providing endpoints for:
    - **Transaction & User Data:** Fetching historical and current transaction data for linked customers.
    - **Loyalty Campaign Management:** Creating, editing, and managing reward campaigns and their underlying policies.
- **API Documentation:** Providing up-to-date and interactive documentation for merchant integration.
- **Webhook Management:** Enabling merchants to configure and manage webhook endpoints for real-time transaction and user activity events.

### 6.2 Data Ingestion & Normalization
- **Plaid Webhook Listener:** Securely receiving and processing incoming Plaid webhooks (e.g., `TRANSACTIONS_REMOVED`, `SYNC_UPDATES_AVAILABLE`).
- **Real-time Sync:** Triggering transaction fetch requests in response to Plaid events to ensure data is current.
- **Normalization Engine:** Converting raw Plaid data into a standardized "Basis Record" format (consistent merchant naming, category mapping, and currency normalization).
- **Persistence:** Storing normalized records in the SQLite database for evaluation by the reward engine.

### 6.3 Multi-Tenant Data Management
- **Organization Onboarding:** Providing an administrative API for Basis Ops to provision new Merchant organizations.
- **Tenant Isolation:** Ensuring strict data partitioning between merchant accounts to prevent unauthorized data access.

### 6.4 Core Processing Logic
- **Plaid Integration:** Handling secure communication with Plaid and managing merchant-specific access tokens.
- **Reward Engine:** Executing policy formulas against incoming transaction data to determine award eligibility.
- **Aggregation & Reporting:** Calculating the real-time financial exposure and accrual metrics for each campaign.

---

## 7. API Reference (Administrative)

The platform provides a secure RESTful API for Basis Ops and Merchant Admin operations.

### 7.1 Public Endpoints
- **GET `/v1/public/merchants/branding/:slug`**: Returns visual configuration (colors, logo URL) for a specific merchant. Used for dynamic UI hydration.

### 7.2 Response Envelope
All API responses follow a consistent envelope structure:
- `payload`: The actual data being returned (Object, Array, or Null).
- `error`: An array of error objects (empty if the request was successful).
  - Each error includes a `code` and a `message`.

### 7.2 User & Authentication
- **POST `/v1/auth/register`**: Creates a new User profile. (Restricted to Basis Ops for new Merchant Admins).
- **POST `/v1/auth/login`**: Authenticates a User using Email and Password. Returns a session token (JWT) and the authenticated `User` object.
- **GET `/v1/auth/me`**: Returns the profile of the currently authenticated User.
- **PUT `/v1/users/:id`**: Updates an existing User's details (Name, Profile Pic).
- **DELETE `/v1/users/:id`**: Soft-deletes a User.

### 7.3 Merchant Management
- **POST `/v1/merchants`**: Onboards a new Merchant organization (Basis Ops only).
- **GET `/v1/merchants`**: Lists all Merchants (Basis Ops only).
- **GET `/v1/merchants/:id`**: Returns details for a specific Merchant.
- **PUT `/v1/merchants/:id`**: Updates a Merchant's profile (Branding, Status, Spade settings).
- **DELETE `/v1/merchants/:id`**: Soft-deletes a Merchant and suspends all associated campaigns.

### 7.4 Integration Management
- **POST `/v1/merchants/:id/keys`**: Issues a new API key for a specific Merchant.
- **GET `/v1/merchants/:id/keys`**: Returns all API keys for a Merchant.
- **DELETE `/v1/merchants/:id/keys/:key_id`**: Revokes a specific API key (sets `revoked_at`).
- **POST `/v1/merchants/:id/webhooks`**: Configures a new Webhook endpoint.
- **GET `/v1/merchants/:id/webhooks`**: Returns all Webhook configurations for a Merchant.
- **PUT `/v1/merchants/:id/webhooks/:webhook_id`**: Updates a Webhook's configuration (URL, Secret, Events).
- **DELETE `/v1/merchants/:id/webhooks/:webhook_id`**: Soft-deletes a Webhook configuration.

### 7.5 Campaign & Policy Management
- **POST `/v1/merchants/:id/campaigns`**: Creates a new Campaign for a Merchant.
- **GET `/v1/merchants/:id/campaigns`**: Returns all Campaigns for a Merchant.
- **GET `/v1/merchants/:id/campaigns/:id`**: Returns details for a specific Campaign (including aggregated exposure/accrual).
- **PUT `/v1/merchants/:id/campaigns/:id`**: Updates a Campaign (Name, Budget, Status).
- **POST `/v1/merchants/:id/campaigns/:id/policies`**: Adds a new Policy (reward rule) to a Campaign.
- **GET `/v1/merchants/:id/campaigns/:id/policies`**: Returns all Policies for a Campaign.
- **PUT `/v1/merchants/:id/campaigns/:id/policies/:id`**: Updates a specific Policy's formula or rules.
- **DELETE `/v1/merchants/:id/campaigns/:id/policies/:id`**: Soft-deletes a Policy.

### 7.6 Customer Management
- **GET `/v1/merchants/:id/customers`**: Returns a paginated list of all Customers linked to a Merchant.
    - **Query Params:** `page` (default 1), `limit` (default 50), `q` (search by name/email/external_id).
- **GET `/v1/merchants/:id/customers/:id`**: Returns details for a specific Customer, including linked accounts, total accrual, and active rewards.

---

## 8. Data Schema (SQLite)

### 8.1 Prefixed UUID Convention
All `id` fields across the platform follow a **Prefixed UUID** convention to ensure they are globally unique and easily identifiable by their type.
- **Format:** `[prefix]_[uuid]` (e.g., `mer_550e8400-e29b-41d4-a716-446655440000`)

**Prefix Mapping:**
- `usr_`: User
- `mer_`: Merchant
- `key_`: APIKey
- `whk_`: Webhook
- `cam_`: Campaign
- `pol_`: Policy
- `cus_`: Customer
- `acc_`: LinkedAccount
- `txn_`: Transaction
- `awd_`: Award

### 8.2 User & Access Control (Administrative)
- **User:** Represents administrators and operators who access the platform's internal tools and dashboards.
    - `id`: UUID (Primary Key, prefix `usr_`)
    - `merchant_id`: UUID (FK to Merchant, prefix `mer_`, NULL for Basis Ops)
    - `email`: String (Unique)
    - `password_hash`: String (Securely hashed, e.g., bcrypt)
    - `first_name`: String
    - `last_name`: String
    - `profile_pic_url`: String (Optional)
    - `type`: Enum (`BASIS_OPS`, `MERCHANT_ADMIN`)
    - `last_login_at`: Timestamp
    - `created_at`: Timestamp
    - `updated_at`: Timestamp
    - `deleted_at`: Timestamp (Soft delete)

### 8.3 Merchant & Security
- **Merchant:** 
    - `id`: UUID (Primary Key, prefix `mer_`)
    - `name`: String (Legal name)
    - `slug`: String (URL identifier)
    - `logo_url`: String (Branding)
    - `status`: Enum (`active`, `suspended`, `onboarding`)
    - `branding`: JSONB (Primary color, Secondary color, Favicon, etc.)
    - `plaid_credentials`: JSONB (Encrypted)
    - `spade_settings`: JSONB (Rules for matching)
    - `created_at`: Timestamp
    - `updated_at`: Timestamp
    - `deleted_at`: Timestamp
- **APIKey:** (One Merchant to Many APIKeys) ID (prefix `key_`), MerchantID (FK), Name, KeyHash, SecretHash, Description, LastUsedAt, CreatedAt, UpdatedAt, RevokedAt.
- **Webhook:** (One Merchant to Many Webhooks) ID (prefix `whk_`), MerchantID (FK), Name, EndpointURL, Secret (for signing), Events (e.g., `transaction.cleared`, `award.accrued`), Status, CreatedAt, UpdatedAt, DeletedAt.

### 8.4 Loyalty Entity
- **Campaign:** ID (prefix `cam_`), MerchantID (FK), Name, Status (Active/Paused), TotalBudget, CurrentExposure, StartDate, EndDate, CreatedAt, UpdatedAt, DeletedAt.
- **Policy:** ID (prefix `pol_`), CampaignID (FK), RuleType (e.g., `merchant_id_match`, `category_match`), Formula (e.g., `amount * 0.05`), StartDate, EndDate, CreatedAt, UpdatedAt, DeletedAt.

### 8.5 Financial Data
- **Customer:** Represents the end users who link their accounts via Plaid to participate in reward programs.
    - `id`: UUID (Primary Key, prefix `cus_`)
    - `merchant_id`: UUID (FK to Merchant, prefix `mer_`)
    - `external_id`: String (Unique identifier from the Merchant's system, e.g., CRM ID)
    - `first_name`: String (Optional)
    - `last_name`: String (Optional)
    - `email`: String (Optional)
    - `created_at`: Timestamp
    - `updated_at`: Timestamp
    - `deleted_at`: Timestamp
- **LinkedAccount:** ID (prefix `acc_`), MerchantID (FK), CustomerID (FK to Customer), PlaidAccessToken, PlaidItemId, MaskedAccountNumber, CreatedAt, UpdatedAt, DeletedAt.
- **Transaction:**
    - `id`: UUID (Primary Key, prefix `txn_`)
    - `transaction_id`: String (Plaid ID)
    - `customer_id`: UUID (FK to Customer)
    - `merchant_id`: UUID (FK to Merchant)
    - `amount`: Numeric
    - `merchant_raw`: String
    - `merchant_canonical`: String
    - `category`: String (Optional)
    - `timestamp`: Timestamp
    - `source`: String (e.g., `plaid`)
    - `created_at`: Timestamp
- **Award:** ID (prefix `awd_`), TransactionID (FK), PolicyID (FK), AwardAmount, Timestamp, CreatedAt.

---

## 9. Testing Strategy

The platform employs a multi-layered testing strategy to ensure reliability, security, and multi-tenant isolation.

### 9.1 Backend (Go)
- **Test Organization:**
    - **Unit Tests:** Co-located in the same package (e.g., `services/auth_service_test.go`).
    - **Integration Tests:** Located in a top-level `tests/integration/` directory to facilitate full application bootstrapping and cross-package testing.
- **Frontend Architecture:**
    - **Location:** `basis-admin-fe/` directory.
    - **Framework:** **Angular 17**
    - **Theme:** Based on the **SB Admin 2** Bootstrap template.
- **Test Execution Lifecycle:**
    - **Local Dev Loop:** Developers run unit and DAO tests via `go test` using local SQLite files (fast, frequent).
    - **Integration Suites:** Full suite (including `httptest` and multi-tenant isolation) run locally before pushing.
    - **CI Pipeline (Dockerized):** On every PR, a **Dockerized** test runner (e.g., using `docker-compose` or `testcontainers`) spawns a clean environment to ensure no OS-level discrepancies.
    - **Pre-Deployment:** Automated validation of `AutoMigrate` schema across a clean database before any production rollout.
- **Layered Testing Approach:**
    - **DAO Tests:** Focused on ensuring SQL queries, constraints, and indexes are correctly implemented.
    - **Service Tests:** Mock the DAOs (using the `DBInterface`) to test business logic and orchestration in isolation.
    - **Controller (API) Tests:** Use `httptest` to verify request binding, authentication, and the response envelope.
- **Unit Testing:** Using Go's built-in `testing` package for isolated logic (Reward Engine, Normalization, Formula Evaluation).
- **Integration Test Suite (Containerized):**
    - **Strategy:** Using a specialized test runner that spins up a clean SQLite environment for each test suite.
    - **Teardown:** Each test suite includes a mandatory `Setup` and `Teardown` phase to ensure database files are created, migrated, and then physically deleted (or reset) to ensure zero state leakage between tests.
    - **httptest:** To simulate API requests and verify Gin handlers.
- **Tenant Isolation Tests:** Specialized test cases ensuring one Merchant's API key cannot access another's data.

#### 9.1.1 Core Integration Test Cases
- **Merchant Onboarding:** 
    - **Step:** Create a Merchant named "Shrumps".
    - **Validation:** Verify the record exists in the database with a `mer_` prefix.
- **User Registration:**
    - **Step:** Register a "Basis Ops" user and a "Merchant Admin" user (linked to Shrumps).
    - **Validation:** Verify users are stored with `password_hash` (bcrypt) and correct `type` and `merchant_id`.
- **Authentication & JWT:**
    - **Step:** Authenticate both users via `/v1/auth/login`.
    - **Validation:** 
        - Ensure `payload` contains a valid JWT and the `User` object.
        - Decode the JWT and verify it contains the `sub` (User ID) and `type` (User Type) claims.

### 9.2 Frontend (Angular)
- **Unit Testing:** **Jasmine & Karma** (default) for component and service logic.
- **Component Testing:** Verifying Admin UI states (e.g., "Active" vs "Paused" campaign views).
- **E2E Testing:** **Cypress** or **Playwright** (Optional for later) for critical flows like Merchant Onboarding and Campaign Creation.

### 9.3 Mocking & External Services
- **Plaid Sandbox:** Utilizing Plaid's native sandbox environment for integration flows.
- **Spade Mocking:** Creating a mock service to simulate merchant canonicalization during local development and CI.

---

## 10. Planned Features & Roadmap
- [ ] **Onboarding Wizard:** Streamlined workflow for Basis Ops to provision new merchants.
- [ ] **Exposure Alerting:** Automated notifications when a campaign's accrual exceeds a predefined budget.
- [ ] **Persistent Storage:** Multi-tenant SQLite schema for robust data isolation.
- [ ] **Audit Logs:** Tracking policy changes and campaign status toggles (Pause/Resume).
- [ ] **Plaid Webhook Routing:** Efficiently routing transaction updates to the correct merchant's reward engine.
