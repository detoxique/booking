INSERT INTO users (email, password_hash, role)
VALUES ('test@example.com', '$2a$10$g5B.nFwzjidZ.bISIT1neupNKsstTqRtazroPsHjPBwXBkIvq0zPu', 'admin') 
ON CONFLICT DO NOTHING;

INSERT INTO users (email, password_hash, role)
VALUES ('test2@example.com', '$2a$10$g5B.nFwzjidZ.bISIT1neupNKsstTqRtazroPsHjPBwXBkIvq0zPu', 'user') 
ON CONFLICT DO NOTHING;

INSERT INTO rooms (name, description, capacity)
VALUES ('test room', 'test description', 8);