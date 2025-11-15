from main.core.entities import CharityFundDTO, CharityFundsListDTO
from main.core.exceptions import FundNotFoundError
from main.database.models.charity_fund import FundStatus
from main.service.base import BaseService


class CharityFundService(BaseService):
    async def get_fund(self, fund_id: str) -> CharityFundDTO:
        fund = await self._context.db_manager.get_fund_by_id(fund_id=fund_id)

        if not fund:
            raise FundNotFoundError(f"Fund with id {fund_id} not found")

        return CharityFundDTO.model_validate(fund)

    async def list_funds(
        self,
        category: str | None = None,
        status: FundStatus | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> CharityFundsListDTO:
        funds = await self._context.db_manager.list_funds(
            category=category,
            status=status,
            limit=limit,
            offset=offset,
        )

        total = await self._context.db_manager.count_funds(
            category=category,
            status=status,
        )

        return CharityFundsListDTO(
            items=[CharityFundDTO.model_validate(fund) for fund in funds],
            total=total,
            limit=limit,
            offset=offset,
        )
