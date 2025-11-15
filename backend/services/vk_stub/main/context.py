from dataclasses import dataclass

from main.core.settings import VKStubSettings
from main.database.manager import DBManager
from main.service.manager import ServicesManager


@dataclass(kw_only=True)
class AppContext:
    settings: VKStubSettings
    db_manager: DBManager
    services_manager: ServicesManager
