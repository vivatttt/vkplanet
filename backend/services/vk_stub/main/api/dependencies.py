from fastapi import Depends, Request

from main.context import AppContext


def get_context(request: Request) -> AppContext:
    return request.app.state.context

