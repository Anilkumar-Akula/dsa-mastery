Sum of Squares of First $n$ Natural Numbers
===========================================

This document explains the logic behind calculating the sum of the squares of the first $n$ natural numbers using both iterative and mathematical approaches.

Problem Statement
-----------------

Given a positive integer $n$, find the sum of the squares of all integers from $1$ to $n$.

Equation:

$$1^2 + 2^2 + 3^2 + \\dots + n^2$$

### Examples

**Input (n)CalculationOutput2**$1^2 + 2^2 = 1 + 4$**53**$1^2 + 2^2 + 3^2 = 1 + 4 + 9$**14**

Approach 1: Iterative Logic (Loop)
----------------------------------

### Logic

The iterative approach manually calculates the square of every number in the sequence and adds it to a total.

*   **Initialization:** Set a variable sum to 0.
    
*   **Iteration:** Run a loop from $1$ to $n$.
    
*   **Operation:** In each step, calculate $i \\times i$ and add the result to sum.
    
*   **Termination:** Once the loop reaches $n$, return the total.
    

### Complexity Analysis

*   **Time Complexity:** $O(n)$ — The number of operations increases linearly with $n$.
    
*   **Space Complexity:** $O(1)$ — Only a single variable is needed to store the running total.
    

Approach 2: Mathematical Formula (Optimal)
------------------------------------------

### Logic

Instead of looping, we can use a direct algebraic formula derived from the sum of an arithmetic progression of squares. This allows us to find the answer in "constant time," meaning it takes the same amount of time whether $n$ is $10$ or $10,000,000$.

### The Formula

$$\\text{Sum} = \\frac{n(n + 1)(2n + 1)}{6}$$

### Example Walkthrough ($n = 5$)

1.  **Plug in $n$:** $\\frac{5(5 + 1)(2 \\times 5 + 1)}{6}$
    
2.  **Simplify:** $\\frac{5 \\times 6 \\times 11}{6}$
    
3.  **Result:** $5 \\times 11 = 55$
    

### Complexity Analysis

*   **Time Complexity:** $O(1)$ — Requires only a few arithmetic operations (multiplication and division).
    
*   **Space Complexity:** $O(1)$ — No extra memory is allocated.
    

Handling Integer Overflow
-------------------------

When working with very large values of $n$, multiplying $n(n+1)(2n+1)$ might result in a number larger than what a standard 64-bit integer can hold, even if the final result (after dividing by 6) would fit.

Optimization Trick:

Since we know the final result must be an integer, we can perform partial divisions early to keep the intermediate product smaller:

$$\\left( \\frac{n(n + 1)}{2} \\right) \\times \\left( \\frac{2n + 1}{3} \\right)$$

Comparison Summary
------------------

**FeatureLoop (Naive)Formula (Optimal)Performance**Slower for large $n$**Extremely FastImplementation**Easy to writeRequires memorizing the formula**Use Case**Educational purposes**Production / Competitive Programming**