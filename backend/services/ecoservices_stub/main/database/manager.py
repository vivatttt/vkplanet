from collections.abc import AsyncIterator, Sequence
from contextlib import AsyncExitStack, asynccontextmanager

from sqlalchemy import func, select
from sqlalchemy.dialects.postgresql import insert
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine

from main.database.models.fandomat import FandomatModel


class DBManager:
    def __init__(
        self,
        db_url: str,
        pool_size: int = 10,
        pool_pre_ping: bool = True,
    ) -> None:
        connect_args = {}
        if "sslmode=require" in db_url:
            db_url = db_url.replace("?sslmode=require", "").replace("&sslmode=require", "")
            connect_args["ssl"] = "require"
        
        self._engine = create_async_engine(
            db_url,
            pool_size=pool_size,
            pool_pre_ping=pool_pre_ping,
            connect_args=connect_args,
        )
        self._session_maker = async_sessionmaker(
            self._engine,
            expire_on_commit=False,
        )

    def session(self) -> AsyncSession:
        return self._session_maker.begin()

    async def close(self) -> None:
        await self._engine.dispose()

    @asynccontextmanager
    async def use_or_create_session(
        self,
        current_session: AsyncSession | None,
    ) -> AsyncIterator[AsyncSession]:
        async with AsyncExitStack() as stack:
            if current_session is None:
                session = await stack.enter_async_context(self.session())
            else:
                session = current_session

            yield session

    async def list_fandomats(
        self,
        current_session: AsyncSession | None = None,
    ) -> Sequence[FandomatModel]:
        async with self.use_or_create_session(current_session) as session:
            return (
                await session.scalars(
                    select(FandomatModel).order_by(FandomatModel.id)
                )
            ).all()

    async def count_fandomats(
        self,
        current_session: AsyncSession | None = None,
    ) -> int:
        async with self.use_or_create_session(current_session) as session:
            return (
                await session.scalar(select(func.count(FandomatModel.id))) or 0
            )

    async def bulk_insert_fandomats(
        self,
        fandomats: list[dict],
        current_session: AsyncSession | None = None,
    ) -> None:
        async with self.use_or_create_session(current_session) as session:
            await session.execute(
                insert(FandomatModel).values(fandomats).on_conflict_do_nothing(index_elements=["id"])
            )
