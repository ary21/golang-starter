INSERT INTO users (name, email, password, role, status)
VALUES ('Super Admin', 'admin@example.com', '$2a$10$V7w0h13ndyisrmWdMXKdyOhIxBix8qm3H5/iV3AGzkfNThSYtyJQi', 'super_admin', 'active')
ON CONFLICT (email) DO NOTHING;
