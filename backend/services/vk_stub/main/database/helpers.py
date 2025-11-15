from dataclasses import dataclass


@dataclass(frozen=True)
class Omitted:
    pass


OMITTED = Omitted()


def filter_omitted(**kwargs) -> dict:
    return {key: value for key, value in kwargs.items() if not isinstance(value, Omitted)}

