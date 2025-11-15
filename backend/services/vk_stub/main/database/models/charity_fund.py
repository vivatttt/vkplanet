from datetime import datetime
from enum import Enum

from sqlalchemy import DateTime, Integer, String, Text
from sqlalchemy import Enum as SQLEnum
from sqlalchemy.orm import Mapped, mapped_column
from sqlalchemy.sql import func

from main.database.base import Base


class FundCategory(str, Enum):
    CHILDREN = "children"
    ADULTS = "adults"
    ELDERLY = "elderly"
    ANIMALS = "animals"
    NATURE = "nature"
    CULTURE = "culture"
    URGENT = "urgent"


class FundStatus(str, Enum):
    ACTIVE = "active"
    COMPLETED = "completed"


class CharityFundModel(Base):
    __tablename__ = "charity_funds"

    id: Mapped[str] = mapped_column(String(255), primary_key=True)
    title: Mapped[str] = mapped_column(Text, nullable=False)
    description: Mapped[str] = mapped_column(Text, nullable=False)
    city: Mapped[str] = mapped_column(String(255), nullable=False)
    collected_amount: Mapped[int] = mapped_column(Integer, nullable=False)
    target_amount: Mapped[int] = mapped_column(Integer, nullable=False)
    category: Mapped[FundCategory] = mapped_column(
        SQLEnum(FundCategory), nullable=False, index=True
    )
    status: Mapped[FundStatus] = mapped_column(
        SQLEnum(FundStatus), nullable=False, index=True
    )
    detail_url: Mapped[str] = mapped_column(Text, nullable=False, unique=True)
    image_url: Mapped[str | None] = mapped_column(Text, nullable=True)
    last_updated: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        nullable=False,
        server_default=func.now(),
        onupdate=func.now(),
    )
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=func.now()
    )
