# 数据库初始化指南

## 快速开始

### 1. 创建数据库表

在 MySQL 容器中执行初始化脚本：

```bash
docker exec -i mysql-dev mysql -uroot -proot < scripts/init.sql
```

或者手动执行 SQL：

```bash
# 进入 MySQL 容器
docker exec -it mysql-dev mysql -uroot -proot

# 在 MySQL 命令行中执行：
source /scripts/init.sql
```

### 2. 验证数据库和表

```bash
docker exec mysql-dev mysql -uroot -proot -e "USE test; SHOW TABLES;"
```

### 3. 测试插入数据

```bash
docker exec mysql-dev mysql -uroot -proot -e "USE test; INSERT INTO students (name, age, sex) VALUES ('张三', 20, '男'), ('李四', 21, '女'), ('王五', 22, '男');"
```

### 4. 查询数据

```bash
docker exec mysql-dev mysql -uroot -proot -e "USE test; SELECT * FROM students;"
```

## 配置说明

数据库配置在 `configs/config.yaml` 文件中：

```yaml
data:
  database:
    driver: mysql
    source: root:root@tcp(127.0.0.1:3308)/test?parseTime=True&loc=Local
```

格式说明：
- 用户名：root
- 密码：root
- 主机：127.0.0.1
- 端口：3308 (容器映射端口)
- 数据库：test

## 数据表结构

### students 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键，自增 |
| name | VARCHAR(100) | 学生姓名 |
| age | INT | 学生年龄 |
| sex | VARCHAR(10) | 学生性别 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

## 注意事项

1. 确保容器端口映射正确（3308->3306）
2. 确保 MySQL 容器正在运行
3. 数据库密码要与配置文件中的一致
4. 如果端口不是 3308，请修改 `configs/config.yaml` 中的端口配置
