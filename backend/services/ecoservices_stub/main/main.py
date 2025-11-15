import logging

from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from starlette.middleware.base import BaseHTTPMiddleware

from main.api.middleware import exception_handler_middleware
from main.api.routes import fandomats
from main.context import AppContext
from main.core.settings import EcoServicesStubSettings
from main.database.manager import DBManager
from main.service.fandomat import FandomatService
from main.service.manager import ServicesManager

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s",
)

logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    settings = EcoServicesStubSettings()

    db_manager = DBManager(
        db_url=settings.database_url,
        pool_size=settings.database_pool_size,
        pool_pre_ping=settings.database_pool_pre_ping,
    )

    context = AppContext(
        settings=settings,
        db_manager=db_manager,
        services_manager=ServicesManager(
            fandomat=None,
        ),
    )

    context.services_manager.fandomat = FandomatService(context)

    app.state.context = context

    logger.info("EcoServices Stub service started")

    yield

    await db_manager.close()

    logger.info("EcoServices Stub service stopped")


app = FastAPI(
    title="EcoServices Stub API",
    description="Stub API for eco services",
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

app.include_router(fandomats.router)


@app.get("/health")
async def health_check():
    return {"status": "ok"}
