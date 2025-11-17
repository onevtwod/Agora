# System Design

## Architecture Overview

The application follows a layered architecture pattern:

```
┌─────────────────────────────────────┐
│         HTTP Layer (Gin)            │
│         Handlers + Middleware        │
└─────────────────────────────────────┘
                  │
┌─────────────────────────────────────┐
│         Service Layer               │
│         Business Logic              │
└─────────────────────────────────────┘
                  │
┌─────────────────────────────────────┐
│         Repository Layer            │
│         Data Access (GORM)          │
└─────────────────────────────────────┘
                  │
┌─────────────────────────────────────┐
│         Database (PostgreSQL)       │
└─────────────────────────────────────┘
```

## Database Schema

### Core Entities

**Users**
- id (UUID)
- email (unique)
- name
- password (hashed)
- role (guest, buyer, seller, admin)
- rating
- verified

**Products**
- id (UUID)
- name, description
- price, price_crypto (JSONB)
- images (array)
- category_id, seller_id
- stock, sku
- rating, review_count
- specifications (JSONB)
- tags (array)

**Categories**
- id (UUID)
- name, slug (unique)
- description, image
- parent_id (self-referential)

**Orders**
- id (UUID)
- order_number (unique)
- user_id
- shipping_address, billing_address (JSONB)
- subtotal, shipping, total
- payment_method, payment_currency
- status
- tracking_number

**Order Items**
- id (UUID)
- order_id, product_id
- quantity, price, subtotal

**Reviews**
- id (UUID)
- product_id, user_id
- rating (1-5)
- title, comment
- verified_purchase

**Payments**
- id (UUID)
- order_id (unique)
- address, amount, currency
- status
- transaction_id
- confirmations, required_confirmations
- qr_code
- expires_at

## Authentication Flow

1. User provides credentials
2. Server validates and generates JWT token
3. Token includes user ID, email, and role
4. Client includes token in Authorization header
5. Middleware validates token and extracts user info
6. Handler uses user info for authorization

## Payment Flow

1. User creates order
2. System calculates total in USD
3. Exchange service converts to selected crypto
4. Payment service generates unique address
5. QR code generated for address
6. User sends payment to address
7. System verifies payment via blockchain
8. Order status updated on confirmation

## Service Layer Design

### Exchange Service
- Fetches rates from CoinGecko API
- Caches rates for 5 minutes
- Converts USD to crypto currencies

### Upload Service
- Validates file types and sizes
- Uploads to S3
- Returns public URLs
- Supports deletion

### Payment Service
- Generates addresses for BTC, ETH, USDT
- Verifies transactions via blockchain
- Tracks confirmations
- Generates QR codes

## Error Handling

All errors follow consistent format:
```json
{
  "error": "Error message",
  "code": "ERROR_CODE"
}
```

Common error codes:
- `BAD_REQUEST` - Invalid input
- `UNAUTHORIZED` - Missing/invalid token
- `FORBIDDEN` - Insufficient permissions
- `NOT_FOUND` - Resource not found
- `INTERNAL_ERROR` - Server error

## Security Considerations

1. **Authentication**: JWT tokens with expiration
2. **Authorization**: Role-based access control
3. **Input Validation**: All inputs validated
4. **SQL Injection**: Prevented by GORM
5. **CORS**: Configured for allowed origins
6. **Password**: Hashed before storage
7. **Sensitive Data**: Never returned in responses

## Scalability Considerations

1. **Stateless Design**: No server-side sessions
2. **Database Indexing**: Optimized queries
3. **Connection Pooling**: GORM handles pooling
4. **Caching**: Exchange rates cached
5. **Async Operations**: Background tasks where possible

