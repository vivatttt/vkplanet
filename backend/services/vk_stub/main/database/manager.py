from collections.abc import AsyncIterator, Sequence
from contextlib import AsyncExitStack, asynccontextmanager

from sqlalchemy import and_, func, select, update
from sqlalchemy.dialects.postgresql import insert
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine

from main.database.models.charity_fund import CharityFundModel, FundStatus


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

    async def get_fund_by_id(
        self,
        fund_id: str,
        current_session: AsyncSession | None = None,
    ) -> CharityFundModel | None:
        async with self.use_or_create_session(current_session) as session:
            return await session.scalar(
                select(CharityFundModel).where(CharityFundModel.id == fund_id)
            )

    async def get_fund_by_detail_url(
        self,
        detail_url: str,
        current_session: AsyncSession | None = None,
    ) -> CharityFundModel | None:
        async with self.use_or_create_session(current_session) as session:
            return await session.scalar(
                select(CharityFundModel).where(
                    CharityFundModel.detail_url == detail_url
                )
            )

    async def list_funds(
        self,
        category: str | None = None,
        status: FundStatus | None = None,
        limit: int = 50,
        offset: int = 0,
        current_session: AsyncSession | None = None,
    ) -> Sequence[CharityFundModel]:
        async with self.use_or_create_session(current_session) as session:
            conditions = []

            if category:
                conditions.append(CharityFundModel.category == category)
            if status:
                conditions.append(CharityFundModel.status == status)

            return (
                await session.scalars(
                    select(CharityFundModel)
                    .where(*conditions)
                    .order_by(CharityFundModel.last_updated.desc())
                    .limit(limit)
                    .offset(offset)
                )
            ).all()

    async def create_or_update_fund(
        self,
        fund_id: str,
        title: str,
        description: str,
        city: str,
        collected_amount: int,
        target_amount: int,
        category: str,
        status: FundStatus,
        detail_url: str,
        image_url: str | None = None,
        current_session: AsyncSession | None = None,
    ) -> CharityFundModel:
        async with self.use_or_create_session(current_session) as session:
            values = {
                "id": fund_id,
                "title": title,
                "description": description,
                "city": city,
                "collected_amount": collected_amount,
                "target_amount": target_amount,
                "category": category,
                "status": status,
                "detail_url": detail_url,
                "image_url": image_url,
            }

            await session.execute(
                insert(CharityFundModel)
                .values(**values)
                .on_conflict_do_update(
                    index_elements=["detail_url"],
                    set_={
                        "title": title,
                        "description": description,
                        "collected_amount": collected_amount,
                        "target_amount": target_amount,
                        "status": status,
                        "image_url": image_url,
                    },
                )
            )

            return await session.scalar(
                select(CharityFundModel).where(
                    CharityFundModel.detail_url == detail_url
                )
            )

    async def mark_missing_funds_as_completed(
        self,
        current_urls: list[str],
        current_session: AsyncSession | None = None,
    ) -> None:
        async with self.use_or_create_session(current_session) as session:
            await session.execute(
                update(CharityFundModel)
                .values(status=FundStatus.COMPLETED)
                .where(
                    and_(
                        CharityFundModel.status == FundStatus.ACTIVE,
                        CharityFundModel.detail_url.not_in(current_urls),
                    )
                )
            )

    async def count_funds(
        self,
        category: str | None = None,
        status: FundStatus | None = None,
        current_session: AsyncSession | None = None,
    ) -> int:
        async with self.use_or_create_session(current_session) as session:
            conditions = []

            if category:
                conditions.append(CharityFundModel.category == category)
            if status:
                conditions.append(CharityFundModel.status == status)

            return (
                await session.scalar(
                    select(func.count(CharityFundModel.id)).where(*conditions)
                )
                or 0
            )
