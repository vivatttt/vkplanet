from fastapi import APIRouter, Depends

from main.api.dependencies import get_context
from main.context import AppContext
from main.core.entities import SubscriptionRequest, SubscriptionResponse

router = APIRouter(prefix="/api/v1", tags=["subscriptions"])


@router.post("/purchase/subscription", response_model=SubscriptionResponse)
async def purchase_subscription(
    request: SubscriptionRequest,
    context: AppContext = Depends(get_context),
) -> SubscriptionResponse:
    return await context.services_manager.subscription.purchase_subscription(
        request=request
    )

