FROM migrate/migrate:v4.18.3
COPY server/migrations /migrations
COPY ops/migration/entrypoint.sh /entrypoint.sh
ENTRYPOINT ["/bin/sh", "/entrypoint.sh"]
