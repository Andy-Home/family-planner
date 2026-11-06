#!/bin/bash
cd backend

ID=$(docker ps -aqf "name=^family-db$")
echo "检测数据库容器状态..."
RUNNING=$(docker inspect --format='{{.State.Running}}' $ID 2>/dev/null)
if [ "$RUNNING" == "true" ]; then
    echo "容器已开启"
else
    echo "容器未开启，正在启动数据库容器..."
    docker start $ID
    sleep 5
fi

echo "正在运行后端服务..."
DB_AUTO_MIGRATE=true go run ./cmd/server/main.go