# System Analysis: URL Shortener

This document provides an in-depth technical analysis of the URL Shortener architecture, data flow, and core algorithms.

## 1. High-Level Architecture

The service follows a clean architecture pattern, separating concerns into distinct layers:
- **Transport Layer (Handler)**: Manages HTTP requests/responses and routing.
- **Business Logic Layer (Service)**: Orchestrates the shortening and resolution process.
- **Data Access Layer (Repository)**: Handles PostgreSQL interactions.
- **Utility (Base62)**: Provides pure algorithmic transformation.

```mermaid
graph TD
    Client[Client] -->|HTTP POST /shorten| Handler
    Client -->|HTTP GET /:code| Handler
    Handler --> Service
    Service --> Repository
    Service --> Base62[Base62 Encoder]
    Repository --> DB[(PostgreSQL)]
```

## 2. Core Workflows

### 2.1 Shortening Process (Write Path)
The shortening process uses the database's auto-incrementing ID as the source of truth to ensure uniqueness without collisions.

1.  **Insert**: The long URL is saved to the `urls` table.
2.  **ID Generation**: PostgreSQL returns the generated `SERIAL` (or `BIGSERIAL`) ID.
3.  **Encode**: The ID (e.g., `125`) is converted to a Base62 string (e.g., `23`).
4.  **Update**: The generated `short_code` is saved back to the record for fast lookup.

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as Database

    C->>H: POST /shorten {url}
    H->>S: Shorten(url)
    S->>R: Insert(url)
    R->>DB: INSERT INTO urls ...
    DB-->>R: ID (e.g., 100)
    R-->>S: 100
    S->>S: Base62.Encode(100) -> "1C"
    S->>R: UpdateShortCode(100, "1C")
    R->>DB: UPDATE urls SET short_code = "1C" ...
    S-->>H: "1C"
    H-->>C: 201 Created {"short_code": "1C"}
```

### 2.2 Resolution Process (Read Path)
The resolution path is optimized for speed, performing a single indexed lookup.

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as Database

    C->>H: GET /1C
    H->>S: Resolve("1C")
    S->>R: GetLongURL("1C")
    R->>DB: SELECT long_url FROM urls WHERE short_code = "1C"
    DB-->>R: long_url
    R-->>S: long_url
    S-->>H: long_url
    H-->>C: 302 Found (Location: long_url)
```

## 3. Base62 Algorithm

To keep URLs short, we convert the base-10 database ID into base-64 (or in this case, base-62 to avoid non-URL-safe characters like `+` and `/`).

**Alphabet**: `0-9`, `a-z`, `A-Z` (62 characters)

**Example Transformation**:
- ID `0` -> `0`
- ID `61` -> `Z`
- ID `62` -> `10`
- ID `125` -> `21` (calculated as `2*62^1 + 1*62^0`)

This allows us to represent over 3.5 billion unique URLs with just 6 characters (62^6).

## 4. Database Schema Design

### `urls` Table
| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | BIGSERIAL | Primary Key, used for Base62 encoding. |
| `long_url` | TEXT | The original destination URL. |
| `short_code` | VARCHAR(15) | Indexed unique code for lookups. |
| `created_at` | TIMESTAMP | Audit trail. |

## 5. Scalability & Future Improvements

1.  **Caching**: Implement Redis to cache `short_code -> long_url` mappings. Since short links are immutable, this would achieve near 100% cache hit rate for viral links.
2.  **Distributed ID Generation**: For a multi-region setup, replace `SERIAL` with a distributed ID generator (like Snowflake) to avoid DB bottlenecks.
3.  **Analytics Worker**: Currently, an `analytics` table exists but isn't populated. An asynchronous worker (via a message queue) should record clicks to avoid slowing down the redirect response.
4.  **Custom Aliases**: Allow users to provide their own `short_code` (e.g., `/my-promo`).
