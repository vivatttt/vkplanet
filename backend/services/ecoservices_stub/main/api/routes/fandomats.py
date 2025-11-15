from fastapi import APIRouter, Depends

from main.api.dependencies import get_context
from main.context import AppContext
from main.core.entities import FandomatsListDTO

router = APIRouter(prefix="/api/v1/fandomats", tags=["fandomats"])


@router.get("", response_model=FandomatsListDTO)
async def list_fandomats(
    context: AppContext = Depends(get_context),
) -> FandomatsListDTO:
    return await context.services_manager.fandomat.list_fandomats()
