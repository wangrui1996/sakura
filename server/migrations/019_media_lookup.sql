-- Authorization starts with an asset ID. The material/position index serves the reverse direction.
CREATE INDEX material_media_asset ON material_media(asset_id, role) INCLUDE (material_id);
