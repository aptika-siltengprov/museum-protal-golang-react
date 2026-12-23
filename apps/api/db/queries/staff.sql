-- name: GetStaffMemberByEmail :one
SELECT id, email, display_name, password_hash, is_active, created_at, updated_at
FROM staff_members
WHERE LOWER(email) = LOWER(sqlc.arg(email));

-- name: GetStaffMemberByID :one
SELECT id, email, display_name, password_hash, is_active, created_at, updated_at
FROM staff_members
WHERE id = sqlc.arg(id);

-- name: ListRolesByStaffMemberID :many
SELECT r.id, r.name, r.description
FROM roles r
INNER JOIN staff_member_roles smr ON smr.role_id = r.id
WHERE smr.staff_member_id = sqlc.arg(staff_member_id)
ORDER BY r.name;

-- name: UpsertStaffMember :one
INSERT INTO staff_members (id, email, display_name, password_hash, is_active)
VALUES (
    sqlc.arg(id),
    LOWER(sqlc.arg(email)),
    sqlc.arg(display_name),
    sqlc.narg(password_hash),
    sqlc.arg(is_active)
)
ON CONFLICT ((LOWER(email))) DO UPDATE
SET
    display_name = EXCLUDED.display_name,
    password_hash = EXCLUDED.password_hash,
    is_active = EXCLUDED.is_active,
    updated_at = NOW()
RETURNING id, email, display_name, password_hash, is_active, created_at, updated_at;

-- name: GetRoleByName :one
SELECT id, name, description
FROM roles
WHERE name = sqlc.arg(name);

-- name: AssignStaffMemberRole :exec
INSERT INTO staff_member_roles (staff_member_id, role_id)
VALUES (sqlc.arg(staff_member_id), sqlc.arg(role_id))
ON CONFLICT (staff_member_id, role_id) DO NOTHING;
