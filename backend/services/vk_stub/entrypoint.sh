#!/bin/bash
set -e

echo "Waiting for database to be ready..."
python -c "
import asyncio
import sys
from sqlalchemy import text
from sqlalchemy.ext.asyncio import create_async_engine
from main.core.settings import VKStubSettings

async def wait_for_db():
    settings = VKStubSettings()
    max_retries = 30
    for i in range(max_retries):
        try:
            engine = create_async_engine(settings.database_url, pool_pre_ping=True)
            async with engine.begin() as conn:
                await conn.execute(text('SELECT 1'))
            await engine.dispose()
            print('Database is ready!')
            return
        except Exception as e:
            if i < max_retries - 1:
                print(f'Database is unavailable - sleeping (attempt {i+1}/{max_retries})')
                await asyncio.sleep(2)
            else:
                print(f'Failed to connect to database: {e}')
                sys.exit(1)

asyncio.run(wait_for_db())
"

echo "Running Alembic migrations..."
if [ -n "$DATABASE_URL" ]; then
    sed -i "s|sqlalchemy.url = .*|sqlalchemy.url = ${DATABASE_URL}|" /app/alembic.ini
fi
python -m alembic upgrade head

echo "Starting server..."
exec "$@"

