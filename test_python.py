# This is a single-line comment
"""
This is a multi-line string
also known as a docstring
"""

import os
from typing import List, Dict

def fibonacci(n: int) -> int:
    """Calculate the nth Fibonacci number."""
    if n <= 1:
        return n
    
    a, b = 0, 1
    for i in range(2, n + 1):
        a, b = b, a + b
    
    return b

class Calculator:
    """A simple calculator class."""
    
    def __init__(self, value: float = 0.0):
        self.value = value
    
    def add(self, x: float) -> float:
        """Add x to the current value."""
        self.value += x
        return self.value
    
    def multiply(self, x: float) -> float:
        """Multiply the current value by x."""
        self.value *= x
        return self.value
    
    @property
    def result(self) -> float:
        """Get the current result."""
        return self.value

numbers = [x ** 2 for x in range(10) if x % 2 == 0]

square = lambda x: x ** 2

if __name__ == "__main__":
    calc = Calculator(10)
    calc.add(5)
    calc.multiply(2)
    print(f"Result: {calc.result}")
    print(f"Fibonacci(10) = {fibonacci(10)}")
    print(f"Squares: {numbers}")
    
    try:
        result = 10 / 0
    except ZeroDivisionError as e:
        print(f"Error: {e}")
    finally:
        print("Done")
