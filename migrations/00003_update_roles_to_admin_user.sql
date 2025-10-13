-- +goose Up
-- +goose StatementBegin
-- Update existing role assignments from translator/viewer to role_user
UPDATE users
SET roles = ARRAY(
    SELECT DISTINCT
        CASE
            WHEN role = 'role_translator' OR role = 'role_viewer' THEN 'role_user'
            ELSE role
        END
    FROM unnest(roles) AS role
)
WHERE roles && ARRAY['role_translator', 'role_viewer'];

-- Remove old role policies from casbin_rule table (policy rules, not user assignments)
DELETE FROM casbin_rule
WHERE ptype = 'p' AND v0 IN ('role_translator', 'role_viewer');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: Downgrade is not fully reversible as we lose the distinction between translator and viewer
-- This migration converts all role_user to role_translator for rollback
UPDATE users
SET roles = ARRAY(
    SELECT DISTINCT
        CASE
            WHEN role = 'role_user' THEN 'role_translator'
            ELSE role
        END
    FROM unnest(roles) AS role
)
WHERE roles && ARRAY['role_user'];

-- Re-add translator and viewer role policies
INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
('p', 'role_translator', '/v1/translations/*', 'GET'),
('p', 'role_translator', '/v1/translations/*', 'POST'),
('p', 'role_translator', '/v1/translations/*', 'PUT'),
('p', 'role_translator', '/v1/books/*', 'GET'),
('p', 'role_viewer', '/v1/translations/*', 'GET'),
('p', 'role_viewer', '/v1/books/*', 'GET')
ON CONFLICT DO NOTHING;
-- +goose StatementEnd
