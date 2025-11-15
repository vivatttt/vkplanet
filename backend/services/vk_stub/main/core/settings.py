from pydantic_settings import BaseSettings, SettingsConfigDict


class VKStubSettings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")

    database_url: str = "postgresql+asyncpg://postgres:postgres@localhost:5432/vk_stub"
    database_pool_size: int = 10
    database_pool_pre_ping: bool = True

    parser_update_interval_minutes: int = 10
    parser_update_interval_seconds: int | None = None
    parser_enabled: bool = True

    api_host: str = "0.0.0.0"
    api_port: int = 8001
