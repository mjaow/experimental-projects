# Project purpose

These are small learning projects for understanding distributed systems and operating systems more deeply.

- Keep implementations minimal and easy to follow, rather than production oriented.
- For each learning project, comment what has been implemented to teach the concept, what remains missing for production use, and a brief approach to addressing each relevant gap. Put these explanations beside the applicable code and distinguish existing behavior from proposed extensions. Implement production extensions only when explicitly requested.
- Make only changes needed for the concept being learned.
- Preserve the concept's essential mechanisms; consistent hashing includes virtual nodes.
- For every library, design from the caller's perspective: who uses it, what they build, and how they integrate it. A library is incomplete without a small runnable consumer example demonstrating a realistic use case, commands to run it, and the expected behavior. Keep the example minimal and verify it works.
- Keep only necessary comments. Avoid extra abstractions, dependencies, and configuration.
- Treat technical-choice explanations and tradeoff analysis as essential learning deliverables. Keep implementation code minimal while giving the design rationale enough depth to teach the decision. These explanations take priority over comment brevity.
- When a technical choice has meaningful alternatives, explain beside the relevant code the problem being solved, why this approach fits the example, common production alternatives (even when not implemented), what each gains and sacrifices, and the conditions that would justify choosing differently. Make relevant costs concrete, such as performance, memory, dependencies, correctness, and operational complexity. Avoid comments that merely restate the code.
- Reuse each project's existing directory, including `consistenthash` for the Go consistent hashing project.
- Use `mijun/<feature-name>` for feature branches.
- Keep commits and pull requests focused on the technical change, without agent attribution.
