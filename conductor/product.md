# Product Definition: mcp-pdf-processor

## Objective
A robust Go-based project that wraps the popular [pdfcpu](https://github.com/pdfcpu/pdfcpu) library. It exposes its extensive capabilities via:
1. A standard Command Line Interface (CLI).
2. An MCP (Model Context Protocol) Server for standardized AI integrations.
3. An ADK (Agent Development Kit) Toolkit for native LLM function calling.

## Key Features
1. **Full pdfcpu Command Support:** Exposes the comprehensive command set of pdfcpu (over 40 commands including annotations, booklet, extract, merge, split, validate, watermark, encryption, etc.).
2. **JSON Extraction:** Command and API operation to extract PDF content, metadata, and structure into a standardized JSON format.
3. **JSON Schema Output:** Command and API operation to output the valid JSON Schema required for `pdfcpu` structured PDF generation.
4. **JSON to PDF:** Command and API operation to generate or modify PDF documents using JSON payloads matching the provided schema.

## User Personas
- **AI Agents / LLMs:** Utilizing the MCP server or ADK toolkit to programmatically read, manipulate, and generate PDF documents.
- **Developers / DevOps:** Using the zero-dependency CLI tool for pipeline automation and document processing.