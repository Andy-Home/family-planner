-- 1. 创建占位家庭（id=1）和占位用户（id=1），供旧数据归属
INSERT INTO families (id, name, created_at, updated_at)
VALUES (1, '默认家庭', NOW(), NOW())
ON DUPLICATE KEY UPDATE name = name;

-- 占位用户密码为随机值，无法登录，只做归属占位
INSERT INTO users (id, family_id, username, password_hash, display_name, role, created_at, updated_at)
VALUES (1, 1, '__legacy__', 'disabled', '旧数据', 'admin', NOW(), NOW())
ON DUPLICATE KEY UPDATE username = username;

-- 2. 旧数据补充 family_id
UPDATE children SET family_id = 1 WHERE family_id = 0 OR family_id IS NULL;
UPDATE courses SET family_id = 1 WHERE family_id = 0 OR family_id IS NULL;
UPDATE workout_sessions SET family_id = 1 WHERE family_id = 0 OR family_id IS NULL;