# ota-sim

A Go-based Online Travel Agency (OTA) flight search aggregator that simulates fetching and aggregating flight data.

## Prerequisites

- Go 1.24.0 or higher

## Setup & Installation

### 1. Clone the repository

```bash
git clone https://github.com/fajryhamzah/ota-sim.git
cd ota-sim
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Run the application

```bash
go run .
```

The server will start on port **8080**.

```
Server starting on port 8080...
```

## Key points

- **Multi-provider Search** - Aggregates flight data from 4 different airline providers **concurrently** with **fan-out fan-in** pattern using **go routines**.
- **Caching** - Built-in caching mechanism to optimize repeated searches.
- **Retry with Backoff** - Automatic retry mechanism for failed provider requests.
- **Rate limit** - Implemented rate limit for each providers API call.
- **Flexible Filtering** - Filter results by airlines, price range, duration, cabin class, and number of stops.
- **Multiple Sort Options** - Sort results by price, duration, departure/arrival time, or **best value** with customize scoring algorithm using multiple parameters as the formula.
- **Clear Logging with Request Tracing** - Built-in request tracing and logging middleware for easy debugging.



## Project Architecture

```
ota-sim/
├── main.go                 # Application entry point
├── handlers/               # HTTP request handlers
│   └── FlightSearch.go     # Flight search endpoint handler
├── services/
│   └── flight/             # Flight search business logic
│       ├── flight.go       # Core search service
│       ├── filters/        # Flight filtering logic
│       │   ├── airlines_filter.go
│       │   ├── date_filter.go
│       │   ├── duration_filter.go
│       │   ├── price_filter.go
│       │   ├── number_of_stops_filter.go
│       │   └── origin_destination_filter.go
│       └── sorter/         # Flight sorting logic
├── repository/
│   └── flight/             # Data access layer
│       ├── airasia/        # AirAsia provider implementation
│       ├── batik/          # Batik Air provider implementation
│       ├── garuda/         # Garuda Indonesia provider implementation
│       └── lion/           # Lion Air provider implementation
├── types/                  # Type definitions
├── constants/              # Application constants
├── middlewares/            # HTTP middlewares (tracing, timing)
├── utils/                  # Utility functions
└── samples/                # Sample API responses
```

### Design Overview

The project follows a **layered architecture** pattern:

1. **Handler Layer** (`handlers/`) - Handles HTTP requests, validates input, and returns responses
2. **Service Layer** (`services/`) - Contains business logic for flight search, filtering, and sorting
3. **Repository Layer** (`repository/`) - Abstracts data fetching from multiple airline providers
4. **Types** (`types/`) - Shared data structures and interfaces

#### Brief explanation of the flow

Main Flow:
```
User request -> middlewares -> handler -> service -> fetch per providers via go routine -> fan in result -> caching -> filter -> sort -> return response
```

##### Middlewares
There is two middleware used in this project:
- **Tracer Middleware**: Assign unique id to each request for better logging visibility
- **Request time Middleware**: Assign time of the each request
all of the data is assigned to the **context** that will be pass down to each downstream

##### Handler
In handler layer, request will be normalize and validate before pass it down to the service layer

##### Service
The main logic is happening inside here, basically in this layer, it will:
- **Fetch Data**:
  - will try to fetch from cache first, if does not exist, each providers will be called individually
  - call to providers in happen inside of **go routine** so it run concurently (fan out)
  - each providers have **automatic retry** ability with **rate limit** to guard the API
  - all result from the **go routine** will be combined and merged (fan in) and cached
- **Filter data**:
  - filter chain will be applied for each result that has been merged to decide whether the flight is satisfied by the user request or not
- **Sorting/Ranking data**:
  - data will be sorted by sort method that user decided
  - **best value** sort is the default sort method, it consist of scoring algorithm that consider price, duration and stops for the score

#### Key Design Decisions

- **Concurrent Provider Fetching**: All airline providers are queried concurrently using goroutines, improving response time
- **Cache Strategy**: Search results are cached by origin-destination-date key to reduce redundant API calls
- **Filter Chain**: Filters are applied in sequence (origin/destination → date → airlines → price → duration → stops)
- **Provider Abstraction**: Each airline implements a common `FlightRepositoryInterface`, making it easy to add new providers

## API Reference

### Search Flights

**Endpoint:** `POST /search`

**Request Body:**

```json
{
  "origin": "CGK",
  "destination": "DPS",
  "date": {
    "departure_date": "2025-12-15",
    "arrival_date": ""
  },
  "passengers": "1",
  "cabin_class": "economy",
  "airline_codes": ["AIRASIA", "GARUDA", "BATIK", "LIONAIR"],
  "price_range": {
    "min": 0,
    "max": 2000000
  },
  "max_duration": 300,
  "max_stop": 1,
  "sort": "LOWEST_PRICE"
}
```

#### Request Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `origin` | string | ✅ | Origin airport code (e.g., `CGK`, `DPS`, `SUB`, `SOC`) |
| `destination` | string | ✅ | Destination airport code |
| `date.departure_date` | string | ✅* | Departure date in `YYYY-MM-DD` format |
| `date.arrival_date` | string | ✅* | Arrival date in `YYYY-MM-DD` format |
| `passengers` | string | ❌ | Number of passengers |
| `cabin_class` | string | ❌ | Cabin class: `economy`, `business`, or `executive` |
| `airline_codes` | array | ❌ | Filter by specific airlines. Options: `AIRASIA`, `GARUDA`, `BATIK`, `LIONAIR`. Defaults to all airlines. |
| `price_range.min` | int | ❌ | Minimum price filter (IDR) |
| `price_range.max` | int | ❌ | Maximum price filter (IDR) |
| `max_duration` | int | ❌ | Maximum flight duration in minutes |
| `max_stop` | int | ❌ | Maximum number of stops |
| `sort` | string | ❌ | Sort option (see below) |

*At least one of `departure_date` or `arrival_date` is required.

#### Sort Options

| Value | Description |
|-------|-------------|
| `LOWEST_PRICE` | Sort by price (ascending) |
| `HIGHEST_PRICE` | Sort by price (descending) |
| `SHORTEST_DURATION` | Sort by duration (ascending) |
| `LONGEST_DURATION` | Sort by duration (descending) |
| `QUICKEST_DEPARTURE` | Sort by departure time (ascending) |
| `LATEST_DEPARTURE` | Sort by departure time (descending) |
| `QUICKEST_ARRIVAL` | Sort by arrival time (ascending) |
| `LATEST_ARRIVAL` | Sort by arrival time (descending) |
| `BEST_VALUE` | Sort by best value (price-to-duration ratio) |

#### Supported Airport Codes

| Code | City |
|------|------|
| `CGK` | Jakarta |
| `DPS` | Denpasar |
| `SUB` | Surabaya |
| `SOC` | Boyolali |

### Example Request

```bash
curl -X POST http://localhost:8080/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "CGK",
    "destination": "DPS",
    "date": {
      "departure_date": "2025-12-15"
    },
    "cabin_class": "economy",
    "sort": "LOWEST_PRICE"
  }'
```

### Example Response

```json
{
  "search_criteria": {
    "origin": "CGK",
    "destination": "DPS",
    "date": {
      "departure_date": "2025-12-15",
      "arrival_date": ""
    },
    "price_range": {
      "min": 0,
      "max": 0
    },
    "airline_codes": ["AIRASIA", "BATIK", "GARUDA", "LIONAIR"],
    "max_duration": null,
    "passengers": "",
    "cabin_class": "economy",
    "max_stop": null,
    "sort": "LOWEST_PRICE"
  },
  "metadata": {
    "total_results": 15,
    "providers_queried": 4,
    "providers_succeeded": 4,
    "providers_failed": 0,
    "search_time_ms": 285,
    "cache_hit": false
  },
  "flights": [
    {
      "id": "QZ7250_AirAsia",
      "provider": "AirAsia",
      "airline": {
        "name": "AirAsia",
        "code": "QZ"
      },
      "flight_number": "QZ7250",
      "departure": {
        "airport": "CGK",
        "city": "Jakarta",
        "datetime": "2025-12-15T15:15:00+07:00",
        "timestamp": 1734246900
      },
      "arrival": {
        "airport": "DPS",
        "city": "Denpasar",
        "datetime": "2025-12-15T20:35:00+08:00",
        "timestamp": 1734267300
      },
      "duration": {
        "total_minutes": 260,
        "formatted": "4h 20m"
      },
      "stops": 1,
      "price": {
        "amount": 485000,
        "formatted": "Rp 485,000",
        "currency": "IDR"
      },
      "available_seats": 88,
      "cabin_class": "economy",
      "aircraft": null,
      "amenities": [],
      "baggage": {
        "carry_on": "Cabin baggage only",
        "checked": "Additional fee"
      }
    }
  ]
}
```

## More Examples

### Search with Price Filter

```bash
curl -X POST http://localhost:8080/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "CGK",
    "destination": "DPS",
    "date": {
      "departure_date": "2025-12-15"
    },
    "price_range": {
      "min": 500000,
      "max": 1500000
    },
    "sort": "LOWEST_PRICE"
  }'
```

### Search Specific Airlines Only

```bash
curl -X POST http://localhost:8080/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "CGK",
    "destination": "DPS",
    "date": {
      "departure_date": "2025-12-15"
    },
    "airline_codes": ["GARUDA", "BATIK"],
    "cabin_class": "business"
  }'
```

### Search with Duration and Stops Filter

```bash
curl -X POST http://localhost:8080/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "CGK",
    "destination": "DPS",
    "date": {
      "departure_date": "2025-12-15"
    },
    "max_duration": 180,
    "max_stop": 0,
    "sort": "SHORTEST_DURATION"
  }'
```

for more example request and response, please check the `examples` folder.