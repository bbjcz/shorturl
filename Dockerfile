FROM alpine:3

WORKDIR /app

COPY ./app .

EXPOSE 8888

CMD ["sh", "-c", "./app -duration $DURATION -mysql-addr $MYSQL_ADDR -mysql-password $MYSQL_PASSWORD -redis-addr $REDIS_ADDR -worker-id $WORKER_ID"]