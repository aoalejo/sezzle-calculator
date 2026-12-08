# syntax=docker/dockerfile:1

# Build the frontend bundle.
FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Build the API as a static binary.
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

# Runtime: the server and the built frontend, nothing else.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /server /server
COPY --from=web /web/dist /static
ENV STATIC_DIR=/static PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
