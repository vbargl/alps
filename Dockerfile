# The image of the fork's releases (see FORK.md). frontend/dist is taken as it is
# tracked: the Build workflow checks that it matches the source.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE" \
    -o /alps ./cmd/alps

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /alps /alps
ENTRYPOINT ["/alps"]
CMD ["-config", "/etc/alps/config.toml"]
