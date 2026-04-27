# 🎯 HRM API - Go Fiber + MongoDB

A modern, lightweight **Human Resource Management** REST API built with **[Go Fiber](https://github.com/gofiber/fiber)** (high-performance web framework) and **[MongoDB](https://www.mongodb.com)** (NoSQL database).

---

## 🚀 Features

- ⚡ **High Performance** - Built on Go Fiber's ultra-fast HTTP engine
- 💾 **MongoDB Integration** - Seamless NoSQL database operations
- 🔄 **Full CRUD Operations** - Create, Read, Update, Delete employees
- 📝 **RESTful Design** - Clean and intuitive API endpoints
- 🔒 **Modern Go Standards** - Built with Go 1.25.5

---

## 🛠️ Tech Stack

| Technology | Version | Purpose |
|------------|---------|---------|
| **Go** | 1.25.5 | Programming language |
| **Fiber** | v3.2.0 | Web framework |
| **MongoDB** | v2.5.1 | Database driver |

---

## 📚 API Endpoints

### `GET /employee`
Retrieve all employees from the database.

**Response:**
```json
[
  {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "salary": 75000.00,
    "age": 30.00
  }
]
```

---

### `POST /employee`
Create a new employee.

**Request Body:**
```json
{
  "name": "Jane Smith",
  "salary": 80000.00,
  "age": 28.00
}
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "name": "Jane Smith",
  "salary": 80000.00,
  "age": 28.00
}
```

---

### `PUT /employee/:id`
Update an existing employee by ID.

**Request Body:**
```json
{
  "name": "Updated Name",
  "salary": 85000.00,
  "age": 31.00
}
```

**Note:** Only send fields you want to update. Empty fields are ignored.

---

### `DELETE /employee/:id`
Delete an employee by ID.

**Response:**
```json
"employee deleted"
```

---

## 🏗️ Project Structure

```
hrm-with-go-mongo-fiber/
├── main.go          # Application entry point
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
└── README.md        # This file
```

---

## 🚦 Quick Start

### Prerequisites

- **Go 1.25.5+** installed
- **MongoDB** running locally on `localhost:27017`
- **Port 30000** available

### Installation

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd hrm-with-go-mongo-fiber
   ```

2. **Download dependencies:**
   ```bash
   go mod download
   go mod tidy
   ```

3. **Run the application:**
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:30000`

### Configuration

Update the MongoDB connection URL in [`main.go`](main.go):

```go
const mongoURL = "mongodb://localhost:27017"
```

---

## 📋 Database Schema

### Collection: `employees`

| Field      | Type    | Description              |
|------------|---------|---------------------------|
| `id`      | ObjectId | Auto-generated `_id`      |
| `name`    | String  | Employee full name        |
| `salary`  | Float64 | Employee salary           |
| `age`     | Float64 | Employee age in years     |

---

## 🎨 Code Quality

- **Clean Architecture** - Simple, modular code structure
- **Type Safety** - Strongly typed Go types
- **Error Handling** - Proper error propagation
- **API Documentation** - Comprehensive endpoint docs

---

## 📦 License

This project is open source and available for educational and commercial use.

---

## 📝 Contributing

Contributions, issues, and feature requests are welcome! Feel free to check the [issues list](../../issues) if you want to contribute.

---

## 💬 Support

If you have any questions or need help, feel free to open an issue or pull request.

---

<div align="center">
  <strong>Made with ❤️ using Go Fiber & MongoDB</strong>
</div>
