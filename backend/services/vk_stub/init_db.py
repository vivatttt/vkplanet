import asyncio

from main.database.base import Base
from main.database.manager import DBManager
from main.core.settings import VKStubSettings


async def init_db():
    settings = VKStubSettings()
    
    db_manager = DBManager(
        db_url=settings.database_url,
        pool_size=settings.database_pool_size,
        pool_pre_ping=settings.database_pool_pre_ping,
    )
    
    async with db_manager._engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)
    
    await db_manager.close()
    print("Database initialized successfully!")


if __name__ == "__main__":
    asyncio.run(init_db())


