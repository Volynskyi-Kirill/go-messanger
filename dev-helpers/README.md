# Dev Helpers

## go mod tidy for all services

Run from repo root:

```bash
./dev-helpers/go-mod-tidy-all.sh
```

Services are configured in `dev-helpers/go-services.txt` (one path per line, relative to repo root).

Example:

```txt
.
gateway
message-service
chat-service
```

You can add more services by appending their directories to that file.
