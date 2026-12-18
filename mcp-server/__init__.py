#!/usr/bin/env python3
"""
LorePier MCP Server Package

A Model Context Protocol server that provides access to the LorePier knowledge management API.
"""

__version__ = "1.1.1"
__author__ = "LorePier Team"
__description__ = "LorePier MCP Server - Model Context Protocol server for LorePier API"

from lorepier_mcp_server import LorePierClient, run

__all__ = ["LorePierClient", "run"]
