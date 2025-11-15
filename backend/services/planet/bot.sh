#!/bin/bash

BOT_BIN="/tmp/vk_planet_bot"
BOT_LOG="/tmp/vk_planet_bot.log"
BOT_SRC="cmd/bot/main.go"

stop_bot() {
    echo "Останавливаю все процессы бота..."
    pkill -9 -f "vk_planet_bot" 2>/dev/null
    pkill -9 -f "cmd/bot/main.go" 2>/dev/null
    sleep 1
    echo "✅ Все процессы остановлены"
}

start_bot() {
    echo "Компилирую бота..."
    go build -o "$BOT_BIN" "$BOT_SRC"
    if [ $? -ne 0 ]; then
        echo "❌ Ошибка компиляции"
        exit 1
    fi
    
    echo "Запускаю бота..."
    rm -f "$BOT_LOG"
    nohup "$BOT_BIN" > "$BOT_LOG" 2>&1 &
    sleep 2
    
    RUNNING=$(ps aux | grep "vk_planet_bot" | grep -v grep | wc -l | xargs)
    if [ "$RUNNING" -eq 1 ]; then
        echo "✅ Бот запущен (PID: $(pgrep vk_planet_bot))"
        tail -5 "$BOT_LOG"
    else
        echo "❌ Ошибка запуска, процессов: $RUNNING"
        tail -20 "$BOT_LOG"
    fi
}

status_bot() {
    RUNNING=$(ps aux | grep "vk_planet_bot" | grep -v grep | wc -l | xargs)
    echo "📊 Количество процессов: $RUNNING"
    if [ "$RUNNING" -gt 0 ]; then
        ps aux | grep "vk_planet_bot" | grep -v grep
    fi
}

logs_bot() {
    tail -f "$BOT_LOG"
}

case "$1" in
    start)
        stop_bot
        start_bot
        ;;
    stop)
        stop_bot
        ;;
    restart)
        stop_bot
        start_bot
        ;;
    status)
        status_bot
        ;;
    logs)
        logs_bot
        ;;
    *)
        echo "Использование: $0 {start|stop|restart|status|logs}"
        exit 1
        ;;
esac

