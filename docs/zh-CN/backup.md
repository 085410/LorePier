# LorePier 备份与恢复

使用原部署的 PostgreSQL 镜像版本和扩展。同时备份文档文件或外部对象存储，保留部署配置及用于解密已保存凭据的应用密钥。

```sh
umask 077
docker compose exec -T postgres sh -ec 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > lorepier.dump
```

用 `template0` 创建独立恢复数据库，避免 ParadeDB 默认模板已预置扩展 schema。

```sh
docker compose exec -T postgres sh -ec 'createdb -U "$POSTGRES_USER" -T template0 lorepier_restore_check'
docker compose exec -T postgres sh -ec 'pg_restore -U "$POSTGRES_USER" --exit-on-error --no-owner --no-privileges -d lorepier_restore_check' < lorepier.dump
```

实际冒烟测试已在独立数据库中恢复合成账号。切换恢复后的数据库前，应核对工作区数据、文件存储和检索。
