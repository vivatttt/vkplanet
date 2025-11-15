from datetime import datetime

from pydantic import BaseModel, ConfigDict, HttpUrl

from main.database.models.charity_fund import FundCategory, FundStatus


class CharityFundDTO(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: str
    title: str
    description: str
    city: str
    collected_amount: int
    target_amount: int
    category: FundCategory
    status: FundStatus
    detail_url: HttpUrl
    image_url: HttpUrl | None = None
    last_updated: datetime
    created_at: datetime


class CharityFundsListDTO(BaseModel):
    items: list[CharityFundDTO]
    total: int
    limit: int
    offset: int


class ParsedCharityFund(BaseModel):
    id: str
    title: str
    description: str
    city: str
    collected_amount: int
    target_amount: int
    category: FundCategory
    status: FundStatus
    detail_url: str
    image_url: str | None = None


class DonationRequest(BaseModel):
    fund_id: str
    amount: int


class DonationResponse(BaseModel):
    success: bool
    message: str = "ok"


class SubscriptionRequest(BaseModel):
    service_type: str
    duration_months: int = 1


class SubscriptionResponse(BaseModel):
    success: bool
    message: str = "ok"
