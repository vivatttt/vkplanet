from main.core.entities import SubscriptionRequest, SubscriptionResponse
from main.service.base import BaseService


class SubscriptionService(BaseService):
    async def purchase_subscription(
        self, request: SubscriptionRequest
    ) -> SubscriptionResponse:
        return SubscriptionResponse(success=True, message="ok")
