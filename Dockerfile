# Step 1: build the React website
FROM node:22-alpine AS frontend
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Step 2: build the Go program
FROM golang:1.24-alpine AS backend
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /keynook .

# Step 3: a small final image with only the results of steps 1 and 2
FROM alpine:3.21
RUN adduser -D app
USER app
COPY --from=backend /keynook /keynook
COPY --from=frontend /app/dist /site
ENV STATIC_DIR=/site
EXPOSE 8080
CMD ["/keynook"]
