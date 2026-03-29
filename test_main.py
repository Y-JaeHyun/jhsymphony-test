import pytest
from main import greet, add


def test_greet():
    assert greet("Alice") == "Hello, Alice!"


def test_add_positive_numbers():
    assert add(1, 2) == 3

def test_add_negative_numbers():
    assert add(-1, -2) == -3

def test_add_mixed_sign_numbers():
    assert add(-5, 5) == 0

def test_add_with_zero():
    assert add(0, 7) == 7

def test_add_both_zero():
    assert add(0, 0) == 0

def test_add_floats():
    assert add(1.5, 2.5) == 4.0

def test_add_raises_type_error_for_strings():
    with pytest.raises(TypeError):
        add("a", "b")

def test_add_raises_type_error_for_none():
    with pytest.raises(TypeError):
        add(None, 1)
