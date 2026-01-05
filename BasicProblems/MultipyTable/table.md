Multiplication Table: Iterative vs. Recursive Logic
===================================================

This document explains two different programming paradigms—**Iteration** and **Recursion**—to solve the problem of generating a multiplication table for a given number.

Approach 1: Iterative Logic (Using for Loop)
--------------------------------------------

### Explanation

The iterative approach uses a loop to repeat a block of code a specific number of times. It is the most common way to generate a table because it is easy to read and memory-efficient.

### Logic

1.  **Initialization:** Start a counter variable (usually i) at 1.
    
2.  **Condition:** Check if i is less than or equal to 10.
    
3.  **Operation:** Multiply the number by i and print the result.
    
4.  **Increment:** Increase i by 1 and repeat the process until the condition becomes false.
    

### Complexity

*   **Time Complexity:** $O(n)$ — where $n$ is the number of rows in the table.
    
*   **Space Complexity:** $O(1)$ — No extra memory is allocated; only the counter variable is updated.
    

Approach 2: Recursive Logic (Function Calling Itself)
-----------------------------------------------------

### Explanation

Recursion is a technique where a function calls itself to solve a smaller part of the same problem. To prevent the function from running forever, it must have a **Base Case**.

### Logic

1.  **Base Case:** The function checks if the current multiplier i is greater than 10. If true, it returns (stops).
    
2.  **Operation:** Print the calculation for the current i.
    
3.  **Recursive Step:** The function calls itself again, but passes i + 1 as the new argument.
    
4.  **Unwinding:** Each function call stays in the "Stack" memory until the base case is reached, after which they all close.
    

### Complexity

*   **Time Complexity:** $O(n)$ — The function is called once for every row in the table.
    
*   **Space Complexity:** $O(n)$ — Unlike the loop, each recursive call adds a new layer (frame) to the **System Stack**. If the table was very large, this could lead to a "Stack Overflow."
    

Comparison Summary
------------------

**FeatureIterative (for loop)Recursive (table function)Control Flow**Uses a loop counterUses self-referencing calls**Memory**Efficient (Constant space)Higher (Uses stack memory)**Readability**Very high for simple tasksBetter for complex, branching tasks**Risk**Infinite loop if condition is wrongStack Overflow if base case is missing

Final Notes
-----------

*   **When to use Loops:** For simple, linear tasks like printing a list or a multiplication table. It is faster and uses less memory.
    
*   **When to use Recursion:** For complex problems like searching through folder structures (trees), sorting algorithms, or when a problem can be broken down into identical sub-problems.