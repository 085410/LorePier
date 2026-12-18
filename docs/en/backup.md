# Back up and restore LorePier

Use the PostgreSQL image version and extensions from your original deployment. Back up uploaded files or the external object storage alongside PostgreSQL. Retain the deployment configuration and the application encryption key for stored credentials.

```sh
umask 077
docker compose exec -T postgres sh -ec 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > lorepier.dump
```

Create a separate database using `template0`. This avoids the extension schemas that ParadeDB can preload in the default template.

```sh
docker compose exec -T postgres sh -ec 'createdb -U "$POSTGRES_USER" -T template0 lorepier_restore_check'
docker compose exec -T postgres sh -ec 'pg_restore -U "$POSTGRES_USER" --exit-on-error --no-owner --no-privileges -d lorepier_restore_check' < lorepier.dump
```

The smoke test restored a synthetic account into the separate database. Check your workspace data, file storage, and retrieval before switching to the restored database.
