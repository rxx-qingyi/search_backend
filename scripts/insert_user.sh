#!/bin/bash
# 执行 SQL 插入用户数据

sqlite3 data/search.db << 'EOF'
INSERT INTO users (username, email, password, created_at, updated_at) 
VALUES (
    'testuser',
    'test@example.com',
    '$2a$10$i0QxhymxnW9zFnwMoZWF7.sQqPKx3ecarhh2cCBOoh8JyIOGF9Jwq',
    datetime('now'),
    datetime('now')
);
EOF

echo "用户插入完成！"
echo "验证："
sqlite3 data/search.db "SELECT id, username, email FROM users WHERE username = 'testuser';"

