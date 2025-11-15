import logging

from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from starlette.middleware.base import BaseHTTPMiddleware

from main.api.middleware import exception_handler_middleware
from main.api.routes import donations, funds, subscriptions
from main.context import AppContext
from main.core.settings import VKStubSettings
from main.database.manager import DBManager
from main.service.charity_fund import CharityFundService
from main.service.donation import DonationService
from main.service.manager import ServicesManager
from main.service.subscription import SubscriptionService
from main.tasks.scheduler import TaskScheduler

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s",
)

logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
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
    context.services_manager.donation = DonationService(context)
    context.services_manager.subscription = SubscriptionService(context)

    scheduler = TaskScheduler(context)
    scheduler.start()

    app.state.context = context

    logger.info("VK Stub service started")

    yield

    scheduler.shutdown()
    await db_manager.close()

    logger.info("VK Stub service stopped")


app = FastAPI(
    title="VK Stub API",
    description="Mock API for VK services",
    version="1.0.0",
    lifespan=lifespan,
)

app.add_middleware(BaseHTTPMiddleware, dispatch=exception_handler_middleware)

app.add_middleware(
    CORSMiddleware,
    allow_origins=[
        "https://loonadesign.ru",
        "https://www.loonadesign.ru",
        "http://localhost:5178",
        "http://localhost:5173",
        "*",
    ],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(funds.router)
app.include_router(donations.router)
app.include_router(subscriptions.router)


@app.get("/health")
async def health_check():
    return {"status": "ok"}

