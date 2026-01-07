## Robot Baseball solution

This project solves the October 2025 Jane Street Puzzle [Robot Baseball](https://www.janestreet.com/puzzles/robot-baseball-index/).

Compiling and running main.go as is will print the maximum probability, q, and probability of home run, p, of transitioning from the initial game state of `balls = 0, strikes = 0` to the desired game state `balls = 3, strikes = 2`.

Functions have comments explaining their purpose and how the code fits together, and code should hopefully be generally easy to understand.

Broadly though, the solution proceeds as follows:

1. Define types and constants to make working with states a little easier.

2. Create a map to hold all states, and populate it with *end states* (states where the game is already over).

3. In a nested loop starting from the state `balls = 3, strikes = 2`, and reducing the number of balls or strikes by one each time, calculate the value of each state and the probability of transitioning to subsequent states. This can be done using the general formula for a 2 strategy zero sum game.

4. Using the map of states and transition probabilities between neighbouring states, calculate the probabilities of reaching each state from the initial state `balls = 0, strikes = 0`. Return the probability of reaching `balls = 3, strikes = 2`.

5. Do steps 2-4 for different values of p. The code as is already has a relatively narrow search range after narrowing it down when solving the puzzle. But you could very easily modify this code to start with a larger range, iteratively narrow it and choose more precise values of p as you get closer to the maximum q.

There are some inefficiencies within the code - these include relics from my testing where I calculated transition probabilities to all states so I could visually inspect the results, and wasteful re-initialisation of the state space for every value of p tested. **Regardless, it will get you a solution to 10 d.p. in 1 second.**