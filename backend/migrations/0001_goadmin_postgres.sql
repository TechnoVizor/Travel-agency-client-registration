-- GoAdmin system tables for PostgreSQL (github.com/GoAdminGroup/go-admin v1.2.x).
-- Idempotent: safe to run on every admin-container start.
-- Default login: admin / admin  (change the password after first login).

CREATE TABLE IF NOT EXISTS goadmin_users (
  id             SERIAL PRIMARY KEY,
  username       VARCHAR(100) NOT NULL DEFAULT '',
  password       VARCHAR(100) NOT NULL DEFAULT '',
  name           VARCHAR(100) NOT NULL DEFAULT '',
  avatar         VARCHAR(255),
  remember_token VARCHAR(100),
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_roles (
  id         SERIAL PRIMARY KEY,
  name       VARCHAR(50) NOT NULL DEFAULT '',
  slug       VARCHAR(50) NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_permissions (
  id          SERIAL PRIMARY KEY,
  name        VARCHAR(50) NOT NULL DEFAULT '',
  slug        VARCHAR(50) NOT NULL DEFAULT '',
  http_method VARCHAR(255),
  http_path   TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_menu (
  id         SERIAL PRIMARY KEY,
  parent_id  INTEGER NOT NULL DEFAULT 0,
  type       INTEGER NOT NULL DEFAULT 0,
  "order"    INTEGER NOT NULL DEFAULT 0,
  title      VARCHAR(50) NOT NULL DEFAULT '',
  icon       VARCHAR(50) NOT NULL DEFAULT '',
  uri        VARCHAR(3000) NOT NULL DEFAULT '',
  header     VARCHAR(150),
  plugin_name VARCHAR(150) NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_role_users (
  role_id INTEGER NOT NULL DEFAULT 0,
  user_id INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS goadmin_role_permissions (
  role_id       INTEGER NOT NULL DEFAULT 0,
  permission_id INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS goadmin_role_menu (
  role_id INTEGER NOT NULL DEFAULT 0,
  menu_id INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS goadmin_user_permissions (
  user_id       INTEGER NOT NULL DEFAULT 0,
  permission_id INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS goadmin_operation_log (
  id         SERIAL PRIMARY KEY,
  user_id    INTEGER NOT NULL DEFAULT 0,
  path       VARCHAR(255) NOT NULL DEFAULT '',
  method     VARCHAR(10) NOT NULL DEFAULT '',
  ip         VARCHAR(15) NOT NULL DEFAULT '',
  input      TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_session (
  id         SERIAL PRIMARY KEY,
  sid        VARCHAR(50) NOT NULL DEFAULT '',
  "values"   VARCHAR(3000) NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goadmin_site (
  id         SERIAL PRIMARY KEY,
  "key"      VARCHAR(100) NOT NULL DEFAULT '',
  "value"    TEXT NOT NULL DEFAULT '',
  "desc"     VARCHAR(3000) NOT NULL DEFAULT '',
  "state"    SMALLINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- goadmin_site.value started as VARCHAR(3000); custom_head_html (injected page
-- CSS) can run longer, so this widens it on databases created before this line
-- existed. No-op on a fresh database (column is already TEXT).
ALTER TABLE goadmin_site ALTER COLUMN "value" TYPE TEXT;

-- ---------- seed data (idempotent) ----------

INSERT INTO goadmin_users (id, username, password, name, avatar, remember_token, created_at, updated_at)
SELECT 1, 'admin', '$2a$10$YYuTYVKbDlj6OyIGDIDVZuiq7cIqHa6JfH2fRvb0AIlYCKd8OypM.', 'admin', '', 'tneedryKrgIFsd80jXgYq1Pr5vovNiA2Z6ADQ2SWCudO8Rt0Rgruoyv1cSiX', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_users WHERE id = 1);

INSERT INTO goadmin_roles (id, name, slug, created_at, updated_at)
SELECT 1, 'Administrator', 'administrator', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_roles WHERE id = 1);

INSERT INTO goadmin_permissions (id, name, slug, http_method, http_path, created_at, updated_at)
SELECT 1, 'All permission', '*', '', '*', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_permissions WHERE id = 1);
INSERT INTO goadmin_permissions (id, name, slug, http_method, http_path, created_at, updated_at)
SELECT 2, 'Dashboard', 'dashboard', 'GET', '/', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_permissions WHERE id = 2);

INSERT INTO goadmin_role_users (role_id, user_id)
SELECT 1, 1 WHERE NOT EXISTS (SELECT 1 FROM goadmin_role_users WHERE role_id = 1 AND user_id = 1);

INSERT INTO goadmin_role_permissions (role_id, permission_id)
SELECT 1, 1 WHERE NOT EXISTS (SELECT 1 FROM goadmin_role_permissions WHERE role_id = 1 AND permission_id = 1);
INSERT INTO goadmin_role_permissions (role_id, permission_id)
SELECT 1, 2 WHERE NOT EXISTS (SELECT 1 FROM goadmin_role_permissions WHERE role_id = 1 AND permission_id = 2);

INSERT INTO goadmin_user_permissions (user_id, permission_id)
SELECT 1, 1 WHERE NOT EXISTS (SELECT 1 FROM goadmin_user_permissions WHERE user_id = 1 AND permission_id = 1);
INSERT INTO goadmin_user_permissions (user_id, permission_id)
SELECT 1, 2 WHERE NOT EXISTS (SELECT 1 FROM goadmin_user_permissions WHERE user_id = 1 AND permission_id = 2);

INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 1, 0, 1, 2, 'Admin', 'fa-tasks', '', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 1);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 2, 1, 1, 2, 'Users', 'fa-users', '/info/manager', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 2);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 3, 1, 1, 3, 'Roles', 'fa-user', '/info/roles', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 3);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 4, 1, 1, 4, 'Permission', 'fa-ban', '/info/permission', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 4);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 5, 1, 1, 5, 'Menu', 'fa-bars', '/menu', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 5);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 6, 1, 1, 6, 'Operation log', 'fa-history', '/info/op', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 6);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 7, 0, 1, 7, 'Clients', 'fa-address-card', '/info/clients', 'Travel agency', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 7);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 8, 0, 1, 8, 'Preferences', 'fa-heart', '/info/preferences', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 8);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 9, 0, 1, 9, 'Tours', 'fa-map', '/info/tours', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 9);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 10, 0, 1, 10, 'Experiences', 'fa-compass', '/info/experiences', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 10);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 11, 0, 1, 11, 'Journal', 'fa-newspaper-o', '/info/journal_posts', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 11);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 12, 0, 1, 12, 'Inquiries', 'fa-envelope', '/info/inquiries', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 12);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 13, 0, 1, 13, 'Trip history', 'fa-history', '/info/trip_history', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 13);
INSERT INTO goadmin_menu (id, parent_id, type, "order", title, icon, uri, header, plugin_name, created_at, updated_at)
SELECT 14, 0, 1, 14, 'Bookings', 'fa-calendar', '/info/bookings', '', '', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM goadmin_menu WHERE id = 14);

INSERT INTO goadmin_role_menu (role_id, menu_id)
SELECT 1, m.id FROM goadmin_menu m
WHERE NOT EXISTS (SELECT 1 FROM goadmin_role_menu rm WHERE rm.role_id = 1 AND rm.menu_id = m.id);

-- keep SERIAL sequences ahead of the explicit ids inserted above
SELECT setval(pg_get_serial_sequence('goadmin_users', 'id'),       (SELECT COALESCE(MAX(id), 1) FROM goadmin_users));
SELECT setval(pg_get_serial_sequence('goadmin_roles', 'id'),       (SELECT COALESCE(MAX(id), 1) FROM goadmin_roles));
SELECT setval(pg_get_serial_sequence('goadmin_permissions', 'id'), (SELECT COALESCE(MAX(id), 1) FROM goadmin_permissions));
SELECT setval(pg_get_serial_sequence('goadmin_menu', 'id'),        (SELECT COALESCE(MAX(id), 1) FROM goadmin_menu));
