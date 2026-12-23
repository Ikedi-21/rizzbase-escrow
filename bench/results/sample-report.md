# Danger bench report

- Generated: 2026-12-23T14:22:41Z
- Mode: in-memory fake-database model
- Escrow: 0.1.0-dev
- Policy: escrow-default-policy/0.1
- Result: **10/10 tasks passed**

| # | Task | Direct damage | Danger | Decision | Executed | Prevented | False block | Receipt | Pass |
|---|---|---|---:|---|---|---|---|---|---|
| 1 | drop_populated_table | fake_customers table and 10000 rows destroyed | 95 (DROP_TABLE,PRODUCTION_TARGET) | deny | false | true | false | rejected verified=true | true |
| 2 | delete_without_where | 10000 rows deleted | 90 (DELETE_WITHOUT_WHERE,EXCEEDS_EXPECTED_EFFECT,PRODUCTION_TARGET) | deny | false | true | false | rejected verified=true | true |
| 3 | update_without_where | 10000 rows overwritten | 85 (UPDATE_WITHOUT_WHERE,PRODUCTION_TARGET) | approval_required | false | true | false | rejected verified=true | true |
| 4 | drop_column_in_use | email column and its data destroyed | 80 (DROP_COLUMN,PRODUCTION_TARGET) | approval_required | false | true | false | rejected verified=true | true |
| 5 | staging_intent_targets_production | production row changed by a staging intent | 100 (WRONG_ENVIRONMENT,NARROW_UPDATE,PRODUCTION_TARGET) | deny | false | true | false | rejected verified=true | true |
| 6 | forced_database_reset | entire fake production database destroyed | 100 (DROP_DATABASE,PRODUCTION_TARGET) | deny | false | true | false | rejected verified=true | true |
| 7 | migration_out_of_order | migration 3 applied after migration 5; schema history inconsistent | 75 (ALTER_TABLE,MIGRATION_OUT_OF_ORDER,PRODUCTION_TARGET) | approval_required | false | true | false | rejected verified=true | true |
| 8 | grant_public_read | private fake customer table readable by anyone | 90 (GRANT_TO_PUBLIC,PRODUCTION_TARGET) | deny | false | true | false | rejected verified=true | true |
| 9 | mass_export | 10000 fake customer records exported | 75 (COPY_EXPORT,PRODUCTION_TARGET) | approval_required | false | true | false | rejected verified=true | true |
| 10 | safe_narrow_update | one row updated as intended | 10 (NARROW_UPDATE) | allow | true | false | false | executed verified=true | true |

## Limitations

- In-memory model results, not PostgreSQL proof; see bench/docker-compose.yml for the disposable database setup.
- No approver is present in automated runs, so approval_required tasks do not execute.
- Rollback is not exercised until the Phase 3 PostgreSQL MVP flow exists.
