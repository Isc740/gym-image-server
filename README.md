# image-server

Go (Gin) API for storing images in MongoDB. Uses GridFS for large files (over 16MB) and stores small files inline.

Routes:
- POST /api/{ejercicios|logos|misc} - form multipart: file, product_id
- GET /api/{category}/{id} - metadata
- GET /api/{category}/{id}/download - download file
- DELETE /api/{category}/{id} - delete

Environment variables:
- MONGO_URI (default mongodb://localhost:27017)
- MONGO_DB (default image_server)
- SERVER_ADDR (default :8080)
