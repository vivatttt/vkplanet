from main.core.entities import DonationRequest, DonationResponse
from main.core.exceptions import FundNotFoundError
from main.service.base import BaseService


class DonationService(BaseService):
    async def donate(self, request: DonationRequest) -> DonationResponse:
        fund = await self._context.db_manager.get_fund_by_id(fund_id=request.fund_id)

        if not fund:
            raise FundNotFoundError(f"Fund with id {request.fund_id} not found")

        return DonationResponse(success=True, message="ok")
