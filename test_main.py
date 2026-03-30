import pytest

from main import add, greet, sqrt

def test_greet():
    assert greet("Alice") == "Hello, Alice!"


def test_add():
    assert add(1, 2) == 3


def test_sqrt():
    assert sqrt(9) == 3
    assert sqrt(2.25) == 1.5


def test_sqrt_negative_number_raises_value_error():
    with pytest.raises(ValueError):
        sqrt(-1)
