from main.core.entities import FandomatDTO, FandomatsListDTO
from main.service.base import BaseService


class FandomatService(BaseService):
    async def list_fandomats(self) -> FandomatsListDTO:
        fandomats = await self._context.db_manager.list_fandomats()
        total = await self._context.db_manager.count_fandomats()

        return FandomatsListDTO(
            items=[FandomatDTO.model_validate(fandomat) for fandomat in fandomats],
            total=total,
        )
