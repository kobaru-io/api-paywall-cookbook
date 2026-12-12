"""
Unit tests for build_asset_price: the route price is passed to the x402 SDK as an
AssetAmount because SKALE is not one of the SDK's default asset networks.
"""

from unittest.mock import patch

import pytest

NETWORK = "eip155:1187947933"
ASSET = "0x85889c8c714505E0c94b30fcfcF64fE3Ac8FCb20"


def test_uses_facilitator_metadata_and_atomic_amount():
    from app import build_asset_price

    metadata = {"address": ASSET, "name": "Bridged USDC (SKALE)", "version": "2", "decimals": 6}
    with patch("app.fetch_network_config_from_facilitator", return_value=metadata):
        price = build_asset_price("https://facilitator.test", NETWORK, ASSET, "$0.10")

    assert price == {
        "amount": "100000",
        "asset": ASSET,
        "extra": {"name": "Bridged USDC (SKALE)", "version": "2"},
    }


def test_falls_back_to_usdc_metadata_when_facilitator_lookup_fails():
    from app import build_asset_price

    with patch("app.fetch_network_config_from_facilitator", return_value=None):
        price = build_asset_price("https://facilitator.test", NETWORK, ASSET, "0.25")

    assert price["amount"] == "250000"
    assert price["extra"] == {"name": "USDC", "version": "2"}


@pytest.mark.parametrize("price", ["free", "$0", "-$1"])
def test_rejects_invalid_or_non_positive_price(price):
    from app import build_asset_price

    with patch("app.fetch_network_config_from_facilitator", return_value=None):
        with pytest.raises(ValueError):
            build_asset_price("https://facilitator.test", NETWORK, ASSET, price)


def test_rejects_non_evm_network():
    from app import build_asset_price

    with pytest.raises(ValueError):
        build_asset_price("https://facilitator.test", "solana:mainnet", ASSET, "$0.10")
