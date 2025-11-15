from fastapi import APIRouter, Depends

from main.api.dependencies import get_context
from main.context import AppContext
from main.core.entities import DonationRequest, DonationResponse

router = APIRouter(prefix="/api/v1", tags=["donations"])


@router.post("/donate", response_model=DonationResponse)
async def donate(
    request: DonationRequest,
    context: AppContext = Depends(get_context),
) -> DonationResponse:
    return await context.services_manager.donation.donate(request=request)

