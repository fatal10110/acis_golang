package net.sf.l2j.gameserver.model.item.instance;

import net.sf.l2j.gameserver.enums.items.CrystalType;

public class ItemInstance
{
	public static final class Item
	{
		public CrystalType getCrystalType()
		{
			return CrystalType.NONE;
		}
	}
	
	private final int _enchantLevel;
	
	public ItemInstance(int enchantLevel)
	{
		_enchantLevel = enchantLevel;
	}
	
	public int getEnchantLevel()
	{
		return _enchantLevel;
	}
	
	public Item getItem()
	{
		return new Item();
	}
	
	public boolean isWeapon()
	{
		return false;
	}
	
	public Object getItemType()
	{
		return null;
	}
}
