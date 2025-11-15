from pydantic_settings import BaseSettings, SettingsConfigDict


class EcoServicesStubSettings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")

    database_url: str = "postgresql+asyncpg://postgres:postgres@localhost:5432/ecoservices_stub"
    database_pool_size: int = 10
    database_pool_pre_ping: bool = True

    api_host: str = "0.0.0.0"
    api_port: int = 8002

    fantomats_json_path: str = "fantomats.json"
