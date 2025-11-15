import logging

from apscheduler.schedulers.asyncio import AsyncIOScheduler

from main.context import AppContext
from main.parser.dobro_parser import DobroParser

logger = logging.getLogger(__name__)


class TaskScheduler:
    def __init__(self, context: AppContext) -> None:
        self._context = context
        self._scheduler = AsyncIOScheduler()
        self._parser = DobroParser()

    async def update_charity_funds(self) -> None:
        logger.info("Starting charity funds update task")

        try:
            parsed_funds = await self._parser.parse_funds()

            async with self._context.db_manager.session() as session:
                for fund in parsed_funds:
                    await self._context.db_manager.create_or_update_fund(
                        fund_id=fund.id,
                        title=fund.title,
                        description=fund.description,
                        city=fund.city,
                        collected_amount=fund.collected_amount,
                        target_amount=fund.target_amount,
                        category=fund.category,
                        status=fund.status,
                        detail_url=fund.detail_url,
                        image_url=fund.image_url,
                        current_session=session,
                    )

                if parsed_funds:
                    await self._context.db_manager.mark_missing_funds_as_completed(
                        current_urls=[fund.detail_url for fund in parsed_funds],
                        current_session=session,
                    )

            logger.info(f"Successfully updated {len(parsed_funds)} charity funds")

        except Exception as e:
            logger.error(f"Error updating charity funds: {e}", exc_info=True)

    def start(self) -> None:
        if not self._context.settings.parser_enabled:
            logger.info("Parser is disabled, scheduler not started")
            return

        interval_seconds = getattr(
            self._context.settings, 
            "parser_update_interval_seconds", 
            None
        )
        
        if interval_seconds:
            self._scheduler.add_job(
                self.update_charity_funds,
                "interval",
                seconds=interval_seconds,
                id="update_charity_funds",
            )
            logger.info(f"Task scheduler started with {interval_seconds}s interval")
        else:
            self._scheduler.add_job(
                self.update_charity_funds,
                "interval",
                minutes=self._context.settings.parser_update_interval_minutes,
                id="update_charity_funds",
            )
            logger.info(f"Task scheduler started with {self._context.settings.parser_update_interval_minutes}min interval")
        
        self._scheduler.start()
        
        import asyncio
        try:
            loop = asyncio.get_event_loop()
            if loop.is_running():
                asyncio.create_task(self.update_charity_funds())
            else:
                loop.run_until_complete(self.update_charity_funds())
        except Exception as e:
            logger.warning(f"Failed to run initial charity funds update: {e}")

    def shutdown(self) -> None:
        self._scheduler.shutdown()
        logger.info("Task scheduler stopped")

