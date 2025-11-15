from fastapi import APIRouter, Depends, HTTPException

from main.api.dependencies import get_context
from main.context import AppContext
from main.core.entities import CharityFundDTO, CharityFundsListDTO
from main.database.models.charity_fund import FundStatus

router = APIRouter(prefix="/api/v1/funds", tags=["funds"])


@router.get("", response_model=CharityFundsListDTO)
async def list_funds(
    category: str | None = None,
    status: str | None = None,
    limit: int = 50,
    offset: int = 0,
    context: AppContext = Depends(get_context),
) -> CharityFundsListDTO:
    status_enum = None
    if status:
        try:
            status_enum = FundStatus(status.lower())
        except ValueError:
            raise HTTPException(
                status_code=400,
                detail=f"Invalid status: {status}. Must be one of: {[s.value for s in FundStatus]}"
            )
    
    return await context.services_manager.charity_fund.list_funds(
        category=category,
        status=status_enum,
        limit=limit,
        offset=offset,
    )


@router.get("/{fund_id}", response_model=CharityFundDTO)
async def get_fund(
    fund_id: str,
    context: AppContext = Depends(get_context),
) -> CharityFundDTO:
    return await context.services_manager.charity_fund.get_fund(fund_id=fund_id)

