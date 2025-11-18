# Vendor Management API

Go + Fiber + MongoDB API for Vendor Management with 6 User Stories.

## Setup

1. Copy `.env.example` to `.env` and update values.
2. For development: `docker-compose -f docker-compose.dev.yml up`
3. For production: `docker-compose -f docker-compose.prod.yml up --build`

## Environment Variables

- `MONGO_URI`: MongoDB connection URI
- `MONGO_DB_NAME`: Database name
- `APP_PORT`: Application port

## API Documentation

API documentation is generated in the `docs/` directory. Swagger JSON and YAML files are available for import into tools like Postman or Swagger UI.

To regenerate docs after code changes:
```bash
swag init -g cmd/main.go -o docs --parseDependency
```

Note: Swagger UI route is commented out due to version compatibility issues. You can serve the docs separately or use the generated files.

## API Endpoints

- Vendors: `/api/vendors`
- List View: `/api/vendors/list`
- Import/Export: `/api/vendors/import-export`
- Status: `/api/vendors/:id/status`
- Comments: `/api/vendors/:id/comments`
- Ratings: `/api/vendors/:id/ratings`