class VKStubException(Exception):
    pass


class FundNotFoundError(VKStubException):
    pass


class ParserError(VKStubException):
    pass
