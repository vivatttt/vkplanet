import logging

from fastapi import Request, status
from fastapi.responses import JSONResponse

from main.core.exceptions import FundNotFoundError, ParserError, VKStubException

logger = logging.getLogger(__name__)


async def exception_handler_middleware(request: Request, call_next):
    try:
        return await call_next(request)
    except FundNotFoundError as e:
        logger.warning(f"Fund not found: {e}")
        return JSONResponse(
            status_code=status.HTTP_404_NOT_FOUND,
            content={"detail": str(e)},
        )
    except ParserError as e:
        logger.error(f"Parser error: {e}", exc_info=True)
        return JSONResponse(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            content={"detail": "Failed to parse data"},
        )
    except VKStubException as e:
        logger.error(f"VK Stub error: {e}", exc_info=True)
        return JSONResponse(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            content={"detail": str(e)},
        )
    except Exception as e:
        logger.error(f"Unexpected error: {e}", exc_info=True)
        return JSONResponse(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            content={"detail": "Internal server error"},
        )


