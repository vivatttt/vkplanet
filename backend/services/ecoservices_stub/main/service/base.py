from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from main.context import AppContext


class BaseService:
    def __init__(self, context: "AppContext") -> None:
        self._context = context
