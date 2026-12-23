# How LLMs learn to write code

The model in this folder picks one of 12 functions. The models behind coding assistants write code nobody showed them. This tutorial explains how they get there, in plain steps, and what you can borrow for your own examples.

Makers of the newest models do not publish every detail of their training. Everything below comes from published research. The links are in [Sources](#sources).

## The short version

1. A code model reads a huge amount of code and learns to predict what comes next.
2. It is then shown pairs of a request and the code that answers it, so it learns to follow requests.
3. It can also learn from running code, because a test can say whether an answer worked.
4. It is measured by running its answers against tests it has never seen.

Your labeled functions are a small version of steps 2 and 4. The `input:` and `output:` checks are a small version of step 3.

## This folder next to a full-size model

| | This folder | A full-size code model |
|---|---|---|
| Learns from | 12 functions and 53 labels | Terabytes of public code |
| What it learns | Which words point to which function | Which piece of code tends to come next, anywhere |
| What it produces | One of your functions, unchanged | New code, one small piece at a time |
| Can write something new | No | Yes, and it can be wrong |
| How you know it works | Every program is compiled and run during training | Tests on problems kept out of training |
| What it needs | Any CPU, a few seconds | Far more computing power than one machine |

## Step 1: Collect a lot of code

Code models learn from public source code. Codex was a general language model trained further on public code from GitHub, and a version of it powered GitHub Copilot ([Chen et al., 2021][codex]).

Later projects published their data. The Stack is an open dataset of 3.1 TB of permissively licensed source code in 30 programming languages. Developers can check whether their code is in it and ask for it to be removed ([Kocetkov et al., 2022][stack]).

Cleaning the data matters as much as collecting it:

- **Remove copies.** The Stack's authors found that removing near-duplicate files clearly improved the models trained on it ([Kocetkov et al., 2022][stack]).
- **Remove personal data.** The StarCoder team built a step that redacts personal information before training ([Li et al., 2023][starcoder]).

**Your version:** one label points to one function, and nothing private goes into `functions.go`.

## Step 2: Cut the code into tokens

A model does not see letters or lines. The text is cut into tokens: short pieces such as `func`, `Print`, `(` or part of a longer name. Each token becomes a number.

**Your version:** much simpler. A token is a whole word from your labels.

## Step 3: Predict the next token, over and over

This is where most of the learning happens. The model is shown code with the end hidden and asked for the next token. It is corrected, and the process repeats an enormous number of times. Nobody has to label anything, because the code itself is the answer key.

Two published examples show the scale:

- **StarCoderBase** has 15.5 billion parameters and was trained on 1 trillion tokens from more than 80 programming languages, plus GitHub issues, commits and notebooks ([Li et al., 2023][starcoder]).
- **Code Llama** did not start from nothing. It began as Llama 2, which had already learned from general text and code, and was then trained on 500 billion tokens of mostly code, or 1 trillion for the largest version ([Rozière et al., 2023][codellama]).

Nobody gives the model rules for Go or Python. It picks up syntax, common library calls and naming habits because they help it guess the next token.

## Step 4: Fill in the middle

In an editor, you usually want code inserted between what is already above and below the cursor. Models learn this with a simple change to the data: take a file, cut a piece out of the middle, and move it to the end. The model then learns to write the missing piece after seeing both sides. This does not hurt its normal left-to-right writing ([Bavarian et al., 2022][fim]).

StarCoder and the smaller Code Llama models were trained this way ([Li et al., 2023][starcoder]; [Rozière et al., 2023][codellama]).

## Step 5: Teach it to follow requests

After step 3 a model continues code. It does not yet answer "write a function that...". For that it is trained further on pairs: a request, and the code that answers it. Code Llama has separate "Instruct" versions made this way ([Rozière et al., 2023][codellama]).

The pairs come from several places:

- **People** write or collect them.
- **Another model** writes them. Code Alpaca is about 20,000 pairs that a model generated from 21 starting tasks ([Wei et al., 2023][magicoder]).
- **Another model, inspired by real code.** For Magicoder, a model was shown random snippets of open-source code and asked to invent a realistic problem and solution from each. That gave 75,000 pairs. The aim was pairs that are more varied and realistic than a model invents on its own ([Wei et al., 2023][magicoder]).

**Your version:** this is the step `functions.go` copies. A label is the request. The function is the answer.

## Step 6: Learn from running the code

Code has something ordinary writing lacks: you can run it and see whether it works.

**At answer time.** AlphaCode wrote a very large number of candidate programs for each problem, filtered them by how they behaved when run, and grouped the rest. It reached about the level of the median competitor in programming contests ([Li et al., 2022][alphacode]).

**At training time.** In reinforcement learning the model tries, gets a score, and is adjusted toward what scored well. For code, the score has usually come from running the result. SWE-RL used a cheaper score: how close the model's fix is to the real fix that developers merged, learned from the history of open-source projects. Its 70-billion-parameter model solved 41.0% of SWE-bench Verified, a set of real GitHub issues checked by people ([Wei et al., 2025][swerl]).

**Your version:** the `input:` and `output:` lines. No function gets into the model unless its program ran and printed the right thing.

## Step 7: Measure with tests it has not seen

A model can look good by repeating what it saw in training. So it is judged by running its code on problems kept out of training.

| Benchmark | What it contains | How an answer is judged |
|---|---|---|
| HumanEval | 164 programming problems written by hand, because the model had already seen much of GitHub ([Chen et al., 2021][codex]) | Unit tests |
| MBPP | 974 short Python tasks for entry-level programmers, each with three tests ([Austin et al., 2021][mbpp]) | The three tests |
| SWE-bench | 2,294 real issues from 12 Python projects on GitHub ([Jimenez et al., 2023][swebench]) | The project's own tests must pass after the model's change |

Early scores were low. The first Codex solved 28.8% of HumanEval with one attempt per problem ([Chen et al., 2021][codex]). When SWE-bench came out, the best model solved 1.96% of it ([Jimenez et al., 2023][swebench]). Scores have risen a great deal since. The way of checking has stayed the same: run the code.

**Your version:** `requests.txt`. It holds requests that are not labels, and `train` prints how many get the right function.

## Step 8: Adapt a model instead of starting over

Few teams train a model from nothing. They take an existing one and adjust it for their task.

LoRA made this cheap. The original model is frozen, and a small set of extra numbers is trained beside it. For GPT-3 this cut the numbers being trained by a factor of 10,000 and the graphics memory needed by a factor of 3 ([Hu et al., 2021][lora]).

The training data for this is the same kind of pairs as in step 5: a request and its answer.

## So how does a model "learn to code"?

It is never given the rules of a language. It is given examples and a score.

- From predicting the next token, it absorbs how code is usually written.
- From request and answer pairs, it learns to respond to what a person asks.
- From tests, it learns that code which runs correctly is what counts.

That is also why it can be confidently wrong. It produces code that looks like working code. Only running it shows whether it is.

## What to borrow for your own examples

| What the big projects do | What it looks like in this folder |
|---|---|
| Remove duplicates | One label, one function. Use **Check the labels** in `snippets.html`. |
| Pair each request with an answer | `label:` lines above each function |
| Make the requests varied | Say each label several ways |
| Run the code before trusting it | `input:` and `output:` lines, checked on every `train` |
| Test on unseen problems | `requests.txt`, never copied into the labels |
| Keep private data out | No names, keys or customer text in `functions.go` |

## Where to go from here

1. **Grow this model.** Add functions and labels. It stays predictable, and it runs anywhere.
2. **Give a local language model your functions as examples.** A model from ollama.com can read a few of your functions in its prompt and write new ones in the same style. It will sometimes be wrong, so keep running what it writes.
3. **Fine-tune a small open model.** Your labels and programs are already request and answer pairs. Twelve are far too few for this, and it usually needs a graphics card.

Keep `requests.txt` as the measure at every step. If a bigger model does not beat the small one on your own requests, you do not need the bigger model.

## Sources

- [Chen et al., 2021][codex]. Evaluating Large Language Models Trained on Code. Codex and HumanEval.
- [Kocetkov et al., 2022][stack]. The Stack: 3 TB of permissively licensed source code.
- [Li et al., 2023][starcoder]. StarCoder: may the source be with you!
- [Rozière et al., 2023][codellama]. Code Llama: Open Foundation Models for Code.
- [Bavarian et al., 2022][fim]. Efficient Training of Language Models to Fill in the Middle.
- [Wei et al., 2023][magicoder]. Magicoder: Empowering Code Generation with OSS-Instruct. Also describes Code Alpaca.
- [Li et al., 2022][alphacode]. Competition-Level Code Generation with AlphaCode.
- [Wei et al., 2025][swerl]. SWE-RL: Advancing LLM Reasoning via Reinforcement Learning on Open Software Evolution.
- [Austin et al., 2021][mbpp]. Program Synthesis with Large Language Models. MBPP.
- [Jimenez et al., 2023][swebench]. SWE-bench: Can Language Models Resolve Real-World GitHub Issues?
- [Hu et al., 2021][lora]. LoRA: Low-Rank Adaptation of Large Language Models.

[codex]: https://arxiv.org/abs/2107.03374
[stack]: https://arxiv.org/abs/2211.15533
[starcoder]: https://arxiv.org/abs/2305.06161
[codellama]: https://arxiv.org/pdf/2308.12950
[fim]: https://arxiv.org/abs/2207.14255v1
[magicoder]: https://arxiv.org/abs/2312.02120
[alphacode]: https://arxiv.org/abs/2203.07814v1
[swerl]: https://arxiv.org/abs/2502.18449
[mbpp]: https://arxiv.org/abs/2108.07732
[swebench]: https://arxiv.org/abs/2310.06770
[lora]: https://arxiv.org/pdf/2106.09685
