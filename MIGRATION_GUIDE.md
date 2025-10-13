# Role System Migration Guide

## Overview

This document describes the migration from a 3-role system to a 2-role system in the Translator backend application.

**Date**: October 7, 2025
**Version**: 2.0.0
**Migration**: 3 roles → 2 roles

---

## Role Changes

### Previous System (3 Roles)

1. **role_admin** - Full system access
2. **role_translator** - Content management (read/write translations, read books)
3. **role_viewer** - Read-only access

### New System (2 Roles)

1. **role_admin** - Full system access
   - User management (create, update, delete, activate/deactivate)
   - Role assignment
   - All CRUD operations on all resources
   - Platform administration

2. **role_user** - Standard user access
   - Can translate books using AI
   - Manage own book translations
   - Read-only access to own data

---

## Rationale

The migration from 3 roles to 2 roles was made to simplify the role-based access control system for a book translation platform:

1. **Simplified permissions**: The distinction between "translator" and "viewer" was unnecessary for the platform's use case
2. **Better alignment with use cases**:
   - **Admins** manage the platform and users
   - **Users** translate books (everyone who uses the platform is a translator by default)
3. **Reduced complexity**: Fewer roles mean easier permission management and fewer edge cases
4. **Future-proof**: The 2-role system is extensible if more granular permissions are needed later

---

## Migration Strategy

### Database Changes

The migration automatically handles role conversion using database migration:

**Migration File**: `migrations/00002_add_roles_to_users.sql`

```sql
-- Migration automatically converts old roles to new roles:
-- role_translator → role_user
-- role_viewer → role_user
-- role_admin → role_admin (unchanged)

UPDATE casbin_rule
SET v1 = 'role_user'
WHERE v1 IN ('role_translator', 'role_viewer')
AND ptype = 'g';
```

### User Impact

- **Admins**: No changes, retain full access
- **Translators**: Migrated to `role_user`, can still translate books
- **Viewers**: Migrated to `role_user`, upgraded from read-only to full user access

### Permission Changes

#### Before (3 Roles)

```
role_admin:
  - User management
  - Full system access

role_translator:
  - Read/write translations
  - Read books
  - No user management

role_viewer:
  - Read translations
  - Read books
  - No modifications
```

#### After (2 Roles)

```
role_admin:
  - User management
  - Full system access
  - Platform administration

role_user:
  - Translate books using AI
  - Manage own book translations
  - Read-only access to own data
```

---

## Migration Steps

### Automatic Migration (Recommended)

If you're using the migration tool, the role conversion happens automatically:

```bash
# Run migrations
./bin/migrate up

# This will:
# 1. Update casbin_rule table: convert role_translator and role_viewer to role_user
# 2. Preserve role_admin as-is
# 3. Update permission policies in Casbin
```

### Manual Migration (If Needed)

If you need to manually migrate roles:

```sql
-- Connect to your database
psql -U myapp_user -d myapp_db

-- Check current roles
SELECT v0 AS user_id, v1 AS role
FROM casbin_rule
WHERE ptype = 'g'
ORDER BY v1;

-- Convert translator and viewer roles to user role
UPDATE casbin_rule
SET v1 = 'role_user'
WHERE v1 IN ('role_translator', 'role_viewer')
AND ptype = 'g';

-- Verify the changes
SELECT v0 AS user_id, v1 AS role
FROM casbin_rule
WHERE ptype = 'g'
ORDER BY v1;
```

### Verify Migration

After migration, verify that roles have been converted correctly:

```bash
# Check role distribution
psql -U myapp_user -d myapp_db -c "
  SELECT v1 AS role, COUNT(*) AS user_count
  FROM casbin_rule
  WHERE ptype = 'g'
  GROUP BY v1
  ORDER BY v1;
"
```

Expected output:
```
     role      | user_count
---------------+------------
 role_admin    |          1
 role_user     |         XX
```

---

## Code Changes

### Backend Changes

**Updated Files**:
- `internal/auth/casbin.go` - Updated `InitializeDefaultPolicies()` to create 2 roles instead of 3
- `docs/AUTH_SETUP.md` - Updated role documentation
- `CLAUDE.md` - Updated role descriptions

**Permission Policies**:

The default policies in `InitializeDefaultPolicies()` now define 2 roles:

```go
// Old policies (3 roles)
policies := [][]string{
    {"role_admin", "/v1/users", "*"},
    {"role_translator", "/v1/translations", "*"},
    {"role_viewer", "/v1/translations", "GET"},
    // ...
}

// New policies (2 roles)
policies := [][]string{
    {"role_admin", "/v1/users", "*"},
    {"role_admin", "/v1/translations", "*"},
    {"role_user", "/v1/translations", "*"},
    {"role_user", "/v1/books", "GET"},
    // ...
}
```

### Frontend Changes

**Updated Files**:
- `src/types/user.ts` - Updated `RoleType` to `'role_admin' | 'role_user'`
- `src/components/Users/CreateUserModal.tsx` - Updated role checkboxes
- `src/components/Users/AssignRolesModal.tsx` - Updated role selection
- `README.md` - Updated role documentation
- `PROJECT_SUMMARY.md` - Updated role descriptions

**Type Definition**:

```typescript
// Old type (3 roles)
type RoleType = 'role_admin' | 'role_translator' | 'role_viewer';

// New type (2 roles)
type RoleType = 'role_admin' | 'role_user';
```

---

## Rollback Procedure

If you need to rollback to the 3-role system:

### 1. Revert Database Migration

```bash
./bin/migrate down
```

This will revert the migration that converted roles.

### 2. Manually Restore Roles (If Needed)

If automatic rollback doesn't work:

```sql
-- You'll need to manually reassign roles based on your backup
-- Example:
UPDATE casbin_rule
SET v1 = 'role_translator'
WHERE v0 IN (/* list of user IDs who should be translators */)
AND ptype = 'g';

UPDATE casbin_rule
SET v1 = 'role_viewer'
WHERE v0 IN (/* list of user IDs who should be viewers */)
AND ptype = 'g';
```

### 3. Revert Code Changes

```bash
# Checkout previous version
git checkout <previous-commit>

# Rebuild
go build -o bin/api ./cmd/api
```

---

## Backward Compatibility

### API Compatibility

The API remains backward compatible:

- **Endpoint URLs**: No changes
- **Request/Response formats**: No changes
- **Authentication**: JWT tokens continue to work

**Role assignments**:
- Frontend can still send `role_translator` or `role_viewer` in create/update requests
- Backend will automatically convert them to `role_user`
- Old JWT tokens with old role names will still work (Casbin handles the mapping)

### Client Updates

**Frontend applications** should be updated to use the new 2-role system:

1. Update type definitions
2. Update role selection UI
3. Update role display logic

**Old clients** will continue to work but may display outdated role names.

---

## Testing Checklist

After migration, verify the following:

### Database
- [ ] All `role_translator` roles converted to `role_user`
- [ ] All `role_viewer` roles converted to `role_user`
- [ ] `role_admin` roles unchanged
- [ ] No orphaned role entries in `casbin_rule` table

### Backend
- [ ] Casbin policies loaded correctly (check logs)
- [ ] User creation with new roles works
- [ ] Role assignment with new roles works
- [ ] Old role names rejected or auto-converted

### Frontend
- [ ] Create user modal shows 2 roles
- [ ] Assign roles modal shows 2 roles
- [ ] User list displays correct role badges
- [ ] No references to old role names in UI

### Authentication & Authorization
- [ ] Admin users can access all endpoints
- [ ] Standard users can access permitted endpoints
- [ ] Standard users cannot access admin endpoints
- [ ] JWT tokens include correct roles

### API Endpoints
- [ ] `POST /v1/users` accepts new role names
- [ ] `PUT /v1/users/:id/roles` accepts new role names
- [ ] `GET /v1/users` returns users with new role names
- [ ] Old role names in requests are handled gracefully

---

## Troubleshooting

### Issue: Users have no roles after migration

**Solution**:
```sql
-- Check for orphaned users
SELECT u.id, u.username
FROM users u
LEFT JOIN casbin_rule c ON u.id::text = c.v0 AND c.ptype = 'g'
WHERE c.v0 IS NULL;

-- Assign them the default user role
INSERT INTO casbin_rule (ptype, v0, v1)
SELECT 'g', id::text, 'role_user'
FROM users
WHERE id::text NOT IN (SELECT v0 FROM casbin_rule WHERE ptype = 'g');
```

### Issue: Old role names still appearing

**Cause**: Frontend cache or stale JWT token

**Solution**:
1. Clear browser localStorage: `localStorage.clear()`
2. Force logout and login again to get new JWT with updated roles
3. Hard refresh frontend: `Ctrl+Shift+R`

### Issue: Permission denied errors

**Cause**: Casbin policies not updated

**Solution**:
```bash
# Restart the API to reload Casbin policies
docker-compose restart app

# Or if running locally
# Stop and restart: go run ./cmd/api
```

### Issue: Migration fails

**Cause**: Database connection issues or conflicting data

**Solution**:
```bash
# Check migration status
./bin/migrate status

# View detailed error
./bin/migrate up -v

# If stuck, try resetting (WARNING: This will drop all data)
./bin/migrate reset
./bin/migrate up
```

---

## Support

### Questions or Issues

If you encounter issues during migration:

1. Check migration logs: `docker-compose logs app`
2. Verify database state: Connect to PostgreSQL and inspect `casbin_rule` table
3. Review this guide for troubleshooting steps
4. Contact the development team

### Documentation Updates

The following documentation has been updated to reflect the 2-role system:

**Backend**:
- `CLAUDE.md` - Project overview and architecture
- `docs/AUTH_SETUP.md` - Authentication setup guide
- `MIGRATION_GUIDE.md` - This document

**Frontend**:
- `README.md` - Project overview
- `PROJECT_SUMMARY.md` - Feature summary
- `ADMIN_PANEL_SETUP.md` - Technical architecture
- `DEPLOYMENT.md` - Deployment guide
- `QUICK_START.md` - Quick start guide

---

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0.0 | Before Oct 7, 2025 | 3-role system (admin, translator, viewer) |
| 2.0.0 | Oct 7, 2025 | 2-role system (admin, user) |

---

**Migration Guide Version**: 1.0.0
**Last Updated**: October 7, 2025
**Status**: Active
