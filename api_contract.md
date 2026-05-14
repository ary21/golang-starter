# API Contract - Go REST API Starter

This document provides a detailed specification of the API endpoints available in the system.

## Base URL
`http://localhost:8080`

## Standard Response Format
All API responses follow this consistent structure:

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {},
  "errors": null,
  "meta": {
    "total": 100,
    "current_page": 1,
    "last_page": 10,
    "limit": 10
  }
}
```

---

## 1. User Module

Handles user management and internal administrative access.

### Create User
**POST** `/users`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

### List Users
**GET** `/users`

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 10)
- `search` (string): Search by name or email
- `role` (string): Filter by role (`admin`, `user`)

---

## 2. Customer Module

Handles customer profiles and data management.

### Create Customer
**POST** `/customers`

**Request Body:**
```json
{
  "name": "Acme Corp",
  "email": "contact@acme.com",
  "phone": "08123456789",
  "address": "123 Business St, Melbourne, VIC"
}
```

### List Customers
**GET** `/customers`

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 10)
- `search` (string): Search by name, email, or phone
- `status` (string): Filter by status (`active`, `inactive`)

### Get Customer by ID
**GET** `/customers/{id}`

### Update Customer
**PUT** `/customers/{id}`

**Request Body:** (All fields optional for partial update)
```json
{
  "name": "Updated Acme Corp",
  "status": "inactive"
}
```

### Delete Customer
**DELETE** `/customers/{id}`
*(Performs a soft delete by marking the record as deleted and updating the status)*

---

## Error Codes
- `400 Bad Request`: Invalid input format or missing required fields.
- `401 Unauthorized`: Authentication required or invalid tokens.
- `404 Not Found`: Resource does not exist.
- `409 Conflict`: Resource with the same unique identifier (e.g., Email) already exists.
- `422 Unprocessable Entity`: Validation failed for one or more fields.
- `500 Internal Server Error`: Unexpected server-side error.
