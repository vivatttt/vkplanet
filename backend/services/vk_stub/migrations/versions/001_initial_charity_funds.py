"""initial_charity_funds

Revision ID: 001
Revises: 
Create Date: 2025-11-12

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa

revision: str = '001'
down_revision: Union[str, None] = None
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    op.create_table(
        'charity_funds',
        sa.Column('id', sa.String(length=255), nullable=False),
        sa.Column('title', sa.Text(), nullable=False),
        sa.Column('description', sa.Text(), nullable=False),
        sa.Column('city', sa.String(length=255), nullable=False),
        sa.Column('collected_amount', sa.Integer(), nullable=False),
        sa.Column('target_amount', sa.Integer(), nullable=False),
        sa.Column('category', sa.Enum('CHILDREN', 'ADULTS', 'ELDERLY', 'ANIMALS', 'NATURE', 'CULTURE', 'URGENT', name='fundcategory'), nullable=False),
        sa.Column('status', sa.Enum('ACTIVE', 'COMPLETED', name='fundstatus'), nullable=False),
        sa.Column('detail_url', sa.Text(), nullable=False),
        sa.Column('image_url', sa.Text(), nullable=True),
        sa.Column('last_updated', sa.DateTime(timezone=True), server_default=sa.text('now()'), nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), server_default=sa.text('now()'), nullable=False),
        sa.PrimaryKeyConstraint('id')
    )
    op.create_index(op.f('ix_charity_funds_category'), 'charity_funds', ['category'], unique=False)
    op.create_index(op.f('ix_charity_funds_status'), 'charity_funds', ['status'], unique=False)
    op.create_index(op.f('ix_charity_funds_detail_url'), 'charity_funds', ['detail_url'], unique=True)


def downgrade() -> None:
    op.drop_index(op.f('ix_charity_funds_detail_url'), table_name='charity_funds')
    op.drop_index(op.f('ix_charity_funds_status'), table_name='charity_funds')
    op.drop_index(op.f('ix_charity_funds_category'), table_name='charity_funds')
    op.drop_table('charity_funds')

