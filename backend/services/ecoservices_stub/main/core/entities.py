from pydantic import BaseModel, ConfigDict


class FandomatDTO(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: int
    lat: float
    lng: float
    address: str


class FandomatsListDTO(BaseModel):
    items: list[FandomatDTO]
    total: int
