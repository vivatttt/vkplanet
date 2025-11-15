from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from main.service.charity_fund import CharityFundService
    from main.service.donation import DonationService
    from main.service.subscription import SubscriptionService


@dataclass
class ServicesManager:
    charity_fund: "CharityFundService"
    donation: "DonationService"
    subscription: "SubscriptionService"

