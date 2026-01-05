Determining whether an integer is even or odd is a fundamental task in programming. This document outlines the two most common logical approaches to solve this problem.

Logic 1: Using the Modulus Operator (%)
---------------------------------------

### Explanation

The modulus operator calculates the **remainder** left over after one number is divided by another. Since the definition of an even number is any integer divisible by 2, we check for a remainder of zero.

*   **Even Number:** When divided by 2, the remainder is always 0.
    
*   **Odd Number:** When divided by 2, the remainder is always 1.
    

### Logical Condition

> **Even:** number % 2 == 0
> 
> **Odd:** number % 2 != 0 (or number % 2 == 1)

### Complexity Analysis

*   **Time Complexity:** **O(1)** — It requires a single arithmetic operation regardless of the size of the number.
    
*   **Space Complexity:** **O(1)** — No additional memory or data structures are needed.
    

Logic 2: Using Bitwise AND Operator (&)
---------------------------------------

### Explanation

Computers process numbers in binary (base-2). In this system, every bit represents a power of 2, except for the **Least Significant Bit (LSB)**, which represents $2^0$ (or 1).

*   **Even numbers** always end in 0 in binary (e.g., $4 = 100\_2$).
    
*   **Odd numbers** always end in 1 in binary (e.g., $5 = 101\_2$).
    

By performing a bitwise AND operation with 1 (binary 0001), we mask all bits except for the LSB.

### Logical Condition

> **Even:** (number & 1) == 0
> 
> **Odd:** (number & 1) == 1

### Complexity Analysis

*   **Time Complexity:** **O(1)** — Bitwise operations are executed directly by the CPU and are often faster than division/modulus.
    
*   **Space Complexity:** **O(1)** — No extra memory is used.
    

Comparison Summary
------------------

**FeatureModulus (%)Bitwise AND (&)Approach**Arithmetic divisionBinary bit manipulation**Readability**High; very intuitive for beginnersModerate; requires binary knowledge**Performance**StandardExtremely fast on low-level hardware**Best Use Case**General application logicHigh-performance computing / Embedded systems

Final Recommendation
--------------------

*   **Readability First:** Use the **Modulus (%)** operator. It is the industry standard for general-purpose code because its intent is immediately clear to anyone reading it.
    
*   **Optimization First:** Use the **Bitwise (&)** operator in scenarios where every CPU cycle counts, such as in game engines or competitive programming.