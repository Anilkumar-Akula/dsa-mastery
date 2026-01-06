Sum of First $n$ Natural Numbers
================================

This document outlines the three primary methods to calculate the sum of the first $n$ natural numbers, ranging from basic iteration to the optimal mathematical approach.

Problem Statement
-----------------

Given a positive integer $n$, find the total sum of all integers from $1$ to $n$.

**Natural numbers:** $1, 2, 3, 4, \\dots, n$

### Examples

**Input (n)CalculationOutput3**$1 + 2 + 3$**65**$1 + 2 + 3 + 4 + 5$**15**

Approach 1: Iterative Logic (The Loop)
--------------------------------------

### Logic

The iterative approach uses a "greedy" method by physically visiting every number from $1$ to $n$ and adding it to a running total.

*   **Step 1:** Initialize a variable sum to 0.
    
*   **Step 2:** Start a loop from i = 1 up to n.
    
*   **Step 3:** In each step, add i to sum.
    
*   **Step 4:** After the loop finishes, return the sum.
    

### Complexity Analysis

*   **Time Complexity:** $O(n)$ — The time taken grows linearly with the size of $n$.
    
*   **Space Complexity:** $O(1)$ — Only one variable is used to store the sum.
    

Approach 2: Recursive Logic
---------------------------

### Logic

Recursion breaks the problem into a smaller sub-problem: "The sum of $n$ numbers is $n$ plus the sum of all numbers before it."

*   **Recursive Step:** $Sum(n) = n + Sum(n - 1)$
    
*   **Base Case:** If $n = 0$, return $0$ (this stops the process).
    

### Complexity Analysis

*   **Time Complexity:** $O(n)$ — There are $n$ function calls made.
    
*   **Space Complexity:** $O(n)$ — Every function call is stored in the **Call Stack** until the base case is reached. This is less efficient for large values of $n$.
    

Approach 3: Mathematical Formula (Optimal)
------------------------------------------

### Logic

This approach uses **Arithmetic Progression**. The intuition, famously attributed to Carl Friedrich Gauss, involves pairing numbers from the start and the end of the sequence.

*   Pairing $1$ with $n$ gives $(n+1)$.
    
*   Pairing $2$ with $(n-1)$ gives $(n+1)$.
    
*   Since there are $n$ numbers, there are $n/2$ such pairs.
    

### The Formula

$$\\text{Sum} = \\frac{n \\times (n + 1)}{2}$$

### Complexity Analysis

*   **Time Complexity:** $O(1)$ — The result is calculated in a single step regardless of how large $n$ is.
    
*   **Space Complexity:** $O(1)$ — No extra memory is required.
    

Final Comparison
----------------

**FeatureLoop (Iterative)RecursionFormula (Mathematical)Speed**ModerateSlowest**FastestMemory Usage**LowHigh (Stack)**LowReadability**HighModerate**HighScalability**GoodPoor (Risk of Stack Overflow)**Excellent**

### Conclusion

For any production environment or coding interview, the **Formula-Based Approach** is the recommended solution due to its constant time complexity.