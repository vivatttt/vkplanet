from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from main.service.fandomat import FandomatService


@dataclass
class ServicesManager:
    fandomat: "FandomatService"
