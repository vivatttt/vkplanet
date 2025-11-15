import hashlib
import logging
import re

import httpx
from bs4 import BeautifulSoup, Tag

from main.core.entities import ParsedCharityFund
from main.core.exceptions import ParserError
from main.database.models.charity_fund import FundCategory, FundStatus

logger = logging.getLogger(__name__)


class DobroParser:
    BASE_URL = "https://dobro.mail.ru/"

    def __init__(self) -> None:
        self._category_map = {
            "детям": FundCategory.CHILDREN,
            "взрослым": FundCategory.ADULTS,
            "пожилым": FundCategory.ELDERLY,
            "животным": FundCategory.ANIMALS,
            "природе": FundCategory.NATURE,
            "культуре": FundCategory.CULTURE,
            "срочные": FundCategory.URGENT,
        }

    async def fetch_page(self, url: str) -> str:
        async with httpx.AsyncClient(timeout=30.0, follow_redirects=True) as client:
            response = await client.get(url)
            response.raise_for_status()
            return response.text

    def _parse_amount(self, amount_text: str) -> int:
        cleaned = re.sub(r"[^\d]", "", amount_text)
        return int(cleaned) if cleaned else 0

    def _generate_fund_id(self, detail_url: str) -> str:
        return hashlib.md5(detail_url.encode()).hexdigest()[:16]

    def _determine_category_from_text(self, text: str) -> FundCategory:
        text_lower = text.lower()
        for key, value in self._category_map.items():
            if key in text_lower:
                return value
        return FundCategory.CHILDREN

    def _determine_status(self, collected: int, target: int) -> FundStatus:
        return FundStatus.COMPLETED if collected >= target else FundStatus.ACTIVE

    def _extract_city_from_text(self, text: str) -> str:
        cities = [
            "Москва", "Санкт-Петербург", "Ярославль", "Новосибирск",
            "Екатеринбург", "Казань", "Краснодар", "Владивосток",
            "Грозный", "Ростов", "Уфа", "Киров", "Белгород", "Пенза",
            "Зеленоград", "Магнитогорск", "Иркутск", "Вологда"
        ]
        for city in cities:
            if city in text:
                return city
        return "Москва"

    async def _fetch_description(self, url: str) -> str:
        try:
            html = await self.fetch_page(url)
            soup = BeautifulSoup(html, "html.parser")
            
            og_description = soup.find("meta", {"property": "og:description"})
            if og_description and og_description.get("content"):
                og_desc = og_description["content"]
                if len(og_desc) > 100:
                    return og_desc
            
            all_paragraphs = soup.find_all("p")
            description_parts: list[str] = []
            
            for p in all_paragraphs:
                text = p.get_text(strip=True)
                if len(text) > 50:
                    if any(skip in text for skip in [
                        "Собранная сумма", "Что сделаем", "Название фонда", "Помогаем",
                        "помочь", "Дата окончания", "руб."
                    ]):
                        continue
                    
                    description_parts.append(text)
                    
                    if len(" ".join(description_parts)) > 500:
                        break
            
            if description_parts:
                return " ".join(description_parts)
            
            if og_description and og_description.get("content"):
                return og_description["content"]
            
            return ""
        except Exception as e:
            logger.warning(f"Failed to fetch description for {url}: {e}")
            return ""

    async def parse_main_page_projects(self) -> list[ParsedCharityFund]:
        html = await self.fetch_page(self.BASE_URL)
        soup = BeautifulSoup(html, "html.parser")
        
        projects_dict: dict[str, ParsedCharityFund] = {}
        
        cards = soup.find_all("div", class_=lambda x: x and "styles_card__" in str(x))
        
        for card in cards:
            content = card.find("div", class_=lambda x: x and "styles_content__" in str(x))
            if not content:
                continue
            
            img_box = content.find("div", class_=lambda x: x and "styles_imgBox__" in str(x))
            card_text = content.find("div", class_=lambda x: x and "styles_cardText__" in str(x))
            bottom = card.find("div", class_=lambda x: x and "styles_bottom__" in str(x))
            
            if not card_text:
                continue
            
            title_elem = card_text.find(class_=lambda x: x and "styles_cardTitle__" in str(x))
            if not title_elem:
                continue
            
            title = title_elem.get_text(strip=True)
            if not title or len(title) < 10:
                continue
            
            link_elem = card_text.find("a", href=lambda x: x and "/projects/" in x)
            if not link_elem:
                continue
            
            href = link_elem.get("href", "")
            if not href or href.count("/") < 3 or "?action=" in href or "?recipient=" in href or "#" in href:
                continue
            
            if not href.startswith("http"):
                detail_url = f"https://dobro.mail.ru{href}"
            else:
                detail_url = href
            
            if detail_url in projects_dict:
                continue
            
            city = "Москва"
            if img_box:
                city_elem = img_box.find(class_=lambda x: x and "styles_cardCities__" in str(x))
                if city_elem:
                    city_text = city_elem.get_text(strip=True)
                    city = self._extract_city_from_text(city_text)
            
            collected_amount = 0
            target_amount = 1000000
            
            if bottom:
                bottom_text = bottom.get_text(strip=True)
                amounts = re.findall(r"(\d[\d\s]+)\s*руб", bottom_text)
                if len(amounts) >= 2:
                    collected_amount = self._parse_amount(amounts[0])
                    target_amount = self._parse_amount(amounts[1])
            
            image_url = None
            if img_box:
                img = img_box.find("img", src=True)
                if img:
                    src = img.get("src", "")
                    if src:
                        if src.startswith("http"):
                            image_url = src
                        else:
                            image_url = f"https://dobro.mail.ru{src}"
            
            category = self._determine_category_from_text(title)
            fund_id = self._generate_fund_id(detail_url)
            status = self._determine_status(collected_amount, target_amount)
            
            projects_dict[detail_url] = ParsedCharityFund(
                id=fund_id,
                title=title[:500],
                description="",
                city=city[:255],
                collected_amount=collected_amount,
                target_amount=target_amount,
                category=category,
                status=status,
                detail_url=detail_url,
                image_url=image_url,
            )
        
        projects = list(projects_dict.values())
        logger.info(f"Found {len(projects)} unique projects on main page")
        return projects

    async def parse_funds(self) -> list[ParsedCharityFund]:
        try:
            projects = await self.parse_main_page_projects()
            
            funds: list[ParsedCharityFund] = []
            
            for project in projects[:40]:
                description = await self._fetch_description(project.detail_url)
                if not description:
                    description = project.title
                
                funds.append(ParsedCharityFund(
                    id=project.id,
                    title=project.title,
                    description=description[:1000],
                    city=project.city,
                    collected_amount=project.collected_amount,
                    target_amount=project.target_amount,
                    category=project.category,
                    status=project.status,
                    detail_url=project.detail_url,
                    image_url=project.image_url,
                ))
                logger.debug(f"Parsed: {project.title[:60]}")

            logger.info(f"Successfully parsed {len(funds)} charity funds")
            return funds

        except Exception as e:
            logger.error(f"Failed to parse dobro.mail.ru: {e}", exc_info=True)
            raise ParserError(f"Failed to parse dobro.mail.ru: {e}")

