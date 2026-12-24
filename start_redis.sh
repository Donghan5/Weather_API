#!/bin/bash
# Start the Redis container both servers use as a cache.
set -e

NAME=weather_redis

if [ -n "$(docker ps -q -f "name=^$NAME$")" ]; then
	echo "Redis is already running."
elif [ -n "$(docker ps -aq -f "name=^$NAME$")" ]; then
	docker start "$NAME"
else
	docker run --name "$NAME" -p 127.0.0.1:6379:6379 -d redis:7-alpine
fi
