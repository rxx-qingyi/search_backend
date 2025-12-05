-- 插入测试用户
-- 用户名: testuser
-- 邮箱: test@example.com
-- 密码: password123 (已加密)

INSERT INTO users (username, email, password, created_at, updated_at) 
VALUES (
    'testuser',
    'test@example.com',
    '$2a$10$i0QxhymxnW9zFnwMoZWF7.sQqPKx3ecarhh2cCBOoh8JyIOGF9Jwq',
    datetime('now'),
    datetime('now')
);

