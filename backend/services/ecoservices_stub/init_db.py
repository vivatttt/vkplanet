import asyncio
import json
import os
from pathlib import Path

from main.database.base import Base
from main.database.manager import DBManager
from main.core.settings import EcoServicesStubSettings


async def init_db():
    settings = EcoServicesStubSettings()
    
    db_manager = DBManager(
        db_url=settings.database_url,
        pool_size=settings.database_pool_size,
        pool_pre_ping=settings.database_pool_pre_ping,
    )
    
    async with db_manager._engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)
    
    json_path = Path(settings.fantomats_json_path)
    if not json_path.is_absolute():
        json_path = Path(__file__).parent / json_path
    
    if json_path.exists():
        print(f"Loading fandomats from {json_path}")
        with open(json_path, 'r', encoding='utf-8') as f:
            fantomats_data = json.load(f)
        
        fandomats = [
            {
                "id": item["id"],
                "lat": item["lat"],
                "lng": item["lng"],
                "address": item["address"],
            }
            for item in fantomats_data
        ]
        
        async with db_manager.session() as session:
            await db_manager.bulk_insert_fandomats(fandomats, current_session=session)
            await session.commit()
        
        print(f"Loaded {len(fandomats)} fandomats into database")
    else:
        print(f"Warning: JSON file not found at {json_path}")
    
    await db_manager.close()
    print("Database initialized successfully!")


if __name__ == "__main__":
    asyncio.run(init_db())
