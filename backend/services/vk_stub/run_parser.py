import asyncio
import sys
import os

sys.path.insert(0, os.path.dirname(__file__))

from main.tasks.scheduler import TaskScheduler
from main.context import AppContext
from main.core.settings import VKStubSettings
from main.database.manager import DBManager
from main.service.manager import ServicesManager
from main.service.charity_fund import CharityFundService

async def main():
    settings = VKStubSettings()
    db_manager = DBManager(
        db_url=settings.database_url,
        pool_size=settings.database_pool_size,
        pool_pre_ping=settings.database_pool_pre_ping,
    )
    
    context = AppContext(
        settings=settings,
        db_manager=db_manager,
        services_manager=ServicesManager(
            charity_fund=None,
            donation=None,
            subscription=None,
        ),
    )
    
    context.services_manager.charity_fund = CharityFundService(context)
    
    scheduler = TaskScheduler(context)
    await scheduler.update_charity_funds()
    
    await db_manager.close()

if __name__ == "__main__":
    asyncio.run(main())

